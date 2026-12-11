package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"time"

	"regexp"
	"strconv"
	"strings"

	"github.com/gobuffalo/pop/v6"
	"github.com/gofrs/uuid"
	"github.com/teamhanko/hanko/backend/v3/persistence"
	"github.com/teamhanko/hanko/backend/v3/persistence/models"
	"golang.org/x/crypto/bcrypt"

	"golang.org/x/crypto/scrypt"
)

var (
	ErrorPasswordInvalid = errors.New("password invalid")
)

type Password interface {
	VerifyPassword(tx *pop.Connection, userId uuid.UUID, password string, tenantID uuid.UUID) error
	RecoverPassword(tx *pop.Connection, userId uuid.UUID, newPassword string, tenantID uuid.UUID) error
	CreatePassword(tx *pop.Connection, userId uuid.UUID, newPassword string, tenantID uuid.UUID) error
	UpdatePassword(tx *pop.Connection, passwordCredentialModel *models.PasswordCredential, newPassword string) error
	// CompareDummyPassword is meant to make failed logins without a stored password take as long as failed logins
	// with a wrong password. How that is achieved depends on the implementation.
	CompareDummyPassword(password string)
}

type password struct {
	persister persistence.Persister
	dummyHash []byte
}

var fbscryptStringRegexp = regexp.MustCompile(`^\$fbscrypt\$v=(?P<v>[0-9]+),n=(?P<n>[0-9]+),r=(?P<r>[0-9]+),p=(?P<p>[0-9]+)(?:,ss=(?P<ss>[^,]+))?(?:,sk=(?P<sk>[^$]+))?\$(?P<salt>[^$]+)\$(?P<hash>.+)$`)

const (
	FirebaseScryptPrefix = "$fbscrypt"
	FirebaseScryptKeyLen = 32
	MaxPasswordLength    = 72 // The maximum password length supported by bcrypt
	PasswordBcryptCost   = 12 // The bcrypt cost used to hash passwords
)

type FirebaseScryptParameters struct {
	v             string
	memCost       int
	rounds        int
	parallelism   int
	saltSeparator []byte
	signerKey     []byte
	salt          []byte
	rawHash       []byte
}

func NewPasswordService(persister persistence.Persister) Password {
	dummyHash, _ := bcrypt.GenerateFromPassword([]byte("dummy"), PasswordBcryptCost)
	return &password{
		persister,
		dummyHash,
	}
}

func (s password) VerifyPassword(tx *pop.Connection, userId uuid.UUID, password string, tenantID uuid.UUID) error {
	user, err := s.persister.GetUserPersisterWithConnection(tx).Get(userId, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	if user == nil {
		s.CompareDummyPassword(password)
		return ErrorPasswordInvalid
	}

	pw, err := s.persister.GetPasswordCredentialPersisterWithConnection(tx).GetByUserID(userId, tenantID)
	if err != nil {
		return fmt.Errorf("error retrieving password credential: %w", err)
	}

	if pw == nil {
		s.CompareDummyPassword(password)
		return ErrorPasswordInvalid
	}

	if err = s.CompareHashAndPassword(pw.Password, password); err != nil {
		return err
	}

	return nil
}

// CompareDummyPassword compares the password against a bcrypt hash generated at startup with PasswordBcryptCost, the
// same cost used to hash real passwords, so the comparison costs as much as checking a real password.
func (s password) CompareDummyPassword(password string) {
	_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
}

func (s password) CompareHashAndPassword(hash, password string) error {
	if strings.HasPrefix(hash, FirebaseScryptPrefix) {
		if err := s.compareHashAndPasswordFirebaseScrypt(hash, password); err != nil {
			return err
		}

		return nil
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return ErrorPasswordInvalid
	}

	return nil
}

func (s password) compareHashAndPasswordFirebaseScrypt(hash, password string) error {
	parameters, err := ParseFirebaseScryptString(hash)
	if err != nil {
		return fmt.Errorf("could not parse hash data: %w", err)
	}

	derivedKey, err := firebaseScrypt([]byte(password), *parameters)
	if err != nil {
		return fmt.Errorf("could not derive key: %w", err)
	}

	match := subtle.ConstantTimeCompare(derivedKey, parameters.rawHash) == 1
	if !match {
		return ErrorPasswordInvalid
	}

	return nil
}

func firebaseScrypt(password []byte, parameters FirebaseScryptParameters) ([]byte, error) {
	// 1. scrypt step (Firebase computes N as 2^memCost; ensure N fits in int before passing to scrypt.Key)
	if parameters.memCost < 1 || parameters.memCost >= 63 {
		return nil, errors.New("invalid memCost")
	}

	n64 := uint64(1) << parameters.memCost

	if n64 > uint64(math.MaxInt) {
		return nil, errors.New("N does not fit in int")
	}

	N := int(n64)

	fullSalt := append(parameters.salt, parameters.saltSeparator...)

	dk, err := scrypt.Key(
		password,
		fullSalt,
		N,
		parameters.rounds,
		parameters.parallelism,
		FirebaseScryptKeyLen,
	)
	if err != nil {
		return nil, err
	}

	// 2. AES-CTR using dk as key
	block, err := aes.NewCipher(dk)
	if err != nil {
		return nil, err
	}

	stream := cipher.NewCTR(block, make([]byte, aes.BlockSize))

	// 3. Encrypt signerKey directly
	derived := make([]byte, len(parameters.signerKey))
	stream.XORKeyStream(derived, parameters.signerKey)

	return derived, nil
}

// Format and parsing implementation inspired by Supabase.
// See: https://github.com/supabase/auth/blob/v2.189.0/internal/crypto/password.go
func ParseFirebaseScryptString(fbscryptString string) (*FirebaseScryptParameters, error) {
	submatch := fbscryptStringRegexp.FindStringSubmatchIndex(fbscryptString)
	if submatch == nil {
		return nil, errors.New("crypto: incorrect scrypt string format")
	}

	v := string(fbscryptStringRegexp.ExpandString(nil, "$v", fbscryptString, submatch))
	n := string(fbscryptStringRegexp.ExpandString(nil, "$n", fbscryptString, submatch))
	r := string(fbscryptStringRegexp.ExpandString(nil, "$r", fbscryptString, submatch))
	p := string(fbscryptStringRegexp.ExpandString(nil, "$p", fbscryptString, submatch))
	ss := string(fbscryptStringRegexp.ExpandString(nil, "$ss", fbscryptString, submatch))
	sk := string(fbscryptStringRegexp.ExpandString(nil, "$sk", fbscryptString, submatch))
	saltB64 := string(fbscryptStringRegexp.ExpandString(nil, "$salt", fbscryptString, submatch))
	hashB64 := string(fbscryptStringRegexp.ExpandString(nil, "$hash", fbscryptString, submatch))

	if v != "1" {
		return nil, fmt.Errorf("crypto: unsupported version %q", v)
	}

	memory64, err := strconv.ParseInt(n, 10, 0)
	memory := int(memory64)
	if err != nil {
		return nil, fmt.Errorf("crypto: invalid n parameter %q: %w", n, err)
	}
	if memory <= 0 {
		return nil, fmt.Errorf("crypto: invalid n<=0")
	}

	rounds64, err := strconv.ParseInt(r, 10, 0)
	rounds := int(rounds64)
	if err != nil {
		return nil, fmt.Errorf("crypto: invalid r parameter %q: %w", r, err)
	}
	if rounds <= 0 {
		return nil, fmt.Errorf("crypto: invalid r<=0")
	}

	parallelism64, err := strconv.ParseInt(p, 10, 0)
	parallelism := int(parallelism64)
	if err != nil {
		return nil, fmt.Errorf("crypto: invalid p parameter %q: %w", p, err)
	}
	if parallelism <= 0 {
		return nil, fmt.Errorf("crypto: invalid p<=0")
	}

	rawHash, err := base64.StdEncoding.DecodeString(hashB64)
	if err != nil {
		return nil, fmt.Errorf("invalid hash base64: %w", err)
	}

	salt, err := base64.StdEncoding.DecodeString(saltB64)
	if err != nil {
		return nil, fmt.Errorf("invalid salt base64: %w", err)
	}

	signerKey, err := base64.StdEncoding.DecodeString(sk)
	if err != nil {
		return nil, fmt.Errorf("invalid signer key: %w", err)
	}

	saltSeparator, err := base64.StdEncoding.DecodeString(ss)
	if err != nil {
		return nil, fmt.Errorf("invalid salt separator: %w", err)
	}

	input := &FirebaseScryptParameters{
		v:             v,
		memCost:       memory,
		rounds:        rounds,
		parallelism:   parallelism,
		salt:          salt,
		rawHash:       rawHash,
		saltSeparator: saltSeparator,
		signerKey:     signerKey,
	}

	return input, nil
}

func (s password) RecoverPassword(tx *pop.Connection, userId uuid.UUID, newPassword string, tenantID uuid.UUID) error {
	passwordPersister := s.persister.GetPasswordCredentialPersisterWithConnection(tx)

	passwordCredentialModel, err := passwordPersister.GetByUserID(userId, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get password credential by user id: %w", err)
	}

	if passwordCredentialModel == nil {
		err = s.CreatePassword(tx, userId, newPassword, tenantID)
	} else {
		err = s.UpdatePassword(tx, passwordCredentialModel, newPassword)
	}

	if err != nil {
		return err
	}

	return nil
}

func (s password) CreatePassword(tx *pop.Connection, userId uuid.UUID, newPassword string, tenantID uuid.UUID) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), PasswordBcryptCost)
	if err != nil {
		return ErrorPasswordInvalid
	}

	passwordCredentialModel := models.NewPasswordCredential(userId, string(hashedPassword), tenantID)

	err = s.persister.GetPasswordCredentialPersisterWithConnection(tx).Create(*passwordCredentialModel)
	if err != nil {
		return fmt.Errorf("failed to set password: %w", err)
	}

	return nil
}

func (s password) UpdatePassword(tx *pop.Connection, passwordCredentialModel *models.PasswordCredential, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), PasswordBcryptCost)
	if err != nil {
		return ErrorPasswordInvalid
	}

	passwordCredentialModel.Password = string(hashedPassword)
	passwordCredentialModel.UpdatedAt = time.Now().UTC()

	err = s.persister.GetPasswordCredentialPersisterWithConnection(tx).Update(*passwordCredentialModel)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}
