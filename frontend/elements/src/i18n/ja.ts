import { Translation } from "./translations";

export const ja: Translation = {
  headlines: {
    error: "エラーが発生しました",
    loginEmail: "ログインまたはアカウント作成",
    loginEmailNoSignup: "ログイン",
    loginFinished: "ログインしました",
    loginPasscode: "パスコードを入力",
    loginPassword: "パスワードを入力",
    registerAuthenticator: "パスキーを作成",
    registerConfirm: "アカウントを作成しますか？",
    registerPassword: "新しいパスワードを設定",
    otpSetUp: "認証アプリを設定",
    profileEmails: "メールアドレス",
    profilePassword: "パスワード",
    profilePasskeys: "パスキー",
    isPrimaryEmail: "メインのメールアドレス",
    setPrimaryEmail: "メインのメールアドレスに設定",
    createEmail: "新しいメールアドレスを入力",
    createUsername: "新しいユーザー名を入力",
    emailVerified: "確認済み",
    emailUnverified: "未確認",
    emailDelete: "削除",
    renamePasskey: "パスキーの名前を変更",
    deletePasskey: "パスキーを削除",
    lastUsedAt: "最終使用日時",
    createdAt: "作成日時",
    connectedAccounts: "連携しているアカウント",
    deleteAccount: "アカウントを削除",
    accountNotFound: "アカウントが見つかりません",
    signIn: "ログイン",
    signUp: "アカウントを作成",
    selectLoginMethod: "ログイン方法を選択",
    setupLoginMethod: "ログイン方法を設定",
    lastUsed: "最終アクセス",
    ipAddress: "IP アドレス",
    revokeSession: "セッションを終了",
    profileSessions: "セッション",
    mfaSetUp: "多要素認証を設定",
    securityKeySetUp: "セキュリティキーを追加",
    securityKeyLogin: "セキュリティキー",
    otpLogin: "認証コード",
    renameSecurityKey: "セキュリティキーの名前を変更",
    deleteSecurityKey: "セキュリティキーを削除",
    securityKeys: "セキュリティキー",
    authenticatorApp: "認証アプリ",
    authenticatorAppAlreadySetUp: "認証アプリは設定済みです",
    authenticatorAppNotSetUp: "認証アプリを設定",
    trustDevice: "このブラウザを信頼しますか？",
    deleteIdentity: "連携を解除",
  },
  texts: {
    enterPasscode: "メールアドレスに届いたパスコードを入力してください。",
    enterPasscodeNoEmail:
      "メインのメールアドレスに届いたパスコードを入力してください。",
    setupPasskey:
      "パスキーを使うと、簡単かつ安全にアカウントにログインできます。注：生体情報はお使いのデバイスにのみ保存され、誰とも共有されることはありません。",
    createAccount:
      "「{emailAddress}」のアカウントはありません。新しいアカウントを作成しますか？",
    otpEnterVerificationCode:
      "認証アプリに表示されたワンタイムパスワード（OTP）を下に入力してください：",
    otpScanQRCode:
      "認証アプリ（Google Authenticator やその他の TOTP アプリ）で QR コードを読み取ってください。または、OTP の秘密鍵をアプリに手動で入力することもできます。",
    otpSecretKey: "OTP の秘密鍵",
    passwordFormatHint: "{minLength}〜{maxLength} 文字で入力してください。",
    securityKeySetUp:
      "USB、Bluetooth、NFC で接続する専用のセキュリティキーか、お使いの携帯電話を使います。セキュリティキーを接続するか有効にしてから下のボタンをクリックし、表示される手順に従って登録を完了してください。",
    setPrimaryEmail: "このメールアドレスを連絡先に設定します。",
    isPrimaryEmail: "必要なときは、このメールアドレスに連絡します。",
    emailVerified: "このメールアドレスは確認済みです。",
    emailUnverified: "このメールアドレスはまだ確認されていません。",
    emailDelete: "このメールアドレスを削除すると、ログインに使えなくなります。",
    renamePasskey: "パスキーの名前を設定します。",
    deletePasskey: "このパスキーをアカウントから削除します。",
    deleteAccount:
      "このアカウントを削除してもよろしいですか？ すべてのデータがすぐに削除され、元に戻すことはできません。",
    noAccountExists: "「{emailAddress}」のアカウントはありません。",
    selectLoginMethodForFutureLogins:
      "次回からのログインに使う方法を、以下から1つ選んでください。",
    howDoYouWantToLogin: "どの方法でログインしますか？",
    mfaSetUp:
      "多要素認証（MFA）でアカウントを保護しましょう。MFA ではログインの手順が1つ増えるため、パスワードやメールアカウントが漏れても、アカウントの安全は守られます。",
    securityKeyLogin:
      "セキュリティキーを接続するか有効にしてから、下のボタンをクリックしてください。準備ができたら、USB、NFC、またはお使いの携帯電話で使います。表示される手順に従ってログインを完了してください。",
    otpLogin:
      "認証アプリを開いてワンタイムパスワード（OTP）を確認し、下の欄に入力してログインを完了してください。",
    renameSecurityKey: "セキュリティキーの名前を設定します。",
    deleteSecurityKey: "このセキュリティキーをアカウントから削除します。",
    authenticatorAppAlreadySetUp:
      "このアカウントは、多要素認証のための時間ベースのワンタイムパスワード（TOTP）を作る認証アプリで保護されています。",
    authenticatorAppNotSetUp:
      "多要素認証のための時間ベースのワンタイムパスワード（TOTP）を作る認証アプリで、アカウントを保護しましょう。",
    trustDevice:
      "このブラウザを信頼すると、次回のログインでは多要素認証（MFA）のためのワンタイムパスワード（OTP）の入力やセキュリティキーの使用が不要になります。",
  },
  labels: {
    or: "または",
    no: "いいえ",
    yes: "はい",
    email: "メールアドレス",
    continue: "続ける",
    copied: "コピーしました",
    skip: "スキップ",
    save: "保存",
    password: "パスワード",
    passkey: "パスキー",
    passcode: "パスコード",
    signInPassword: "パスワードでログイン",
    signInPasscode: "パスコードでログイン",
    forgotYourPassword: "パスワードをお忘れですか？",
    back: "戻る",
    signInPasskey: "パスキーでログイン",
    registerAuthenticator: "パスキーを作成",
    signIn: "ログイン",
    signUp: "アカウントを作成",
    sendNewPasscode: "新しいコードを送信",
    passwordRetryAfter: "{passwordRetryAfter} 秒後に再試行できます",
    passcodeResendAfter:
      "{passcodeResendAfter} 秒後に新しいコードを申請できます",
    unverifiedEmail: "未確認",
    primaryEmail: "メイン",
    setAsPrimaryEmail: "メインに設定",
    verify: "確認",
    delete: "削除",
    newEmailAddress: "新しいメールアドレス",
    newPassword: "新しいパスワード",
    rename: "名前を変更",
    newPasskeyName: "パスキーの新しい名前",
    addEmail: "メールアドレスを追加",
    createPasskey: "パスキーを作成",
    webauthnUnsupported: "お使いのブラウザはパスキーに対応していません",
    signInWith: "{provider} で続ける",
    deleteAccount: "はい、このアカウントを削除します。",
    emailOrUsername: "メールアドレスまたはユーザー名",
    username: "ユーザー名",
    optional: "任意",
    dontHaveAnAccount: "アカウントをお持ちでないですか？",
    alreadyHaveAnAccount: "すでにアカウントをお持ちですか？",
    changeUsername: "ユーザー名を変更",
    setUsername: "ユーザー名を設定",
    changePassword: "パスワードを変更",
    setPassword: "パスワードを設定",
    revoke: "終了",
    currentSession: "現在のセッション",
    authenticatorApp: "認証アプリ",
    securityKey: "セキュリティキー",
    securityKeyUse: "セキュリティキーを使う",
    newSecurityKeyName: "セキュリティキーの新しい名前",
    createSecurityKey: "セキュリティキーを追加",
    authenticatorAppManage: "認証アプリを管理",
    authenticatorAppAdd: "設定",
    configured: "設定済み",
    useAnotherMethod: "別の方法を使う",
    lastUsed: "最終使用",
    trustDevice: "このブラウザを信頼する",
    staySignedIn: "ログインしたままにする",
    connectAccount: "アカウントを連携",
  },
  errors: {
    somethingWentWrong:
      "技術的なエラーが発生しました。しばらくしてからもう一度お試しください。",
    requestTimeout: "リクエストがタイムアウトしました。",
    invalidPassword: "メールアドレスまたはパスワードが間違っています。",
    invalidPasscode: "入力されたパスコードが正しくありません。",
    passcodeAttemptsReached:
      "パスコードの入力を間違えた回数が多すぎます。新しいコードを申請してください。",
    tooManyRequests:
      "リクエストが多すぎます。しばらく待ってから、もう一度操作してください。",
    unauthorized:
      "セッションの有効期限が切れました。もう一度ログインしてください。",
    invalidWebauthnCredential: "このパスキーはもう使えません。",
    passcodeExpired:
      "パスコードの有効期限が切れました。新しいコードを申請してください。",
    userVerification:
      "ユーザーの確認が必要です。認証に使うデバイスが PIN か生体認証で保護されていることを確認してください。",
    emailAddressAlreadyExistsError:
      "このメールアドレスはすでに登録されています。",
    maxNumOfEmailAddressesReached: "これ以上メールアドレスを追加できません。",
    thirdPartyAccessDenied:
      "アクセスが拒否されました。ユーザーがリクエストを取り消したか、プロバイダーがほかの理由でアクセスを拒否しました。",
    thirdPartyMultipleAccounts:
      "アカウントを特定できません。このメールアドレスは複数のアカウントで使われています。",
    thirdPartyUnverifiedEmail:
      "メールアドレスの確認が必要です。使ったメールアドレスをプロバイダー側で確認してください。",
    signupDisabled: "アカウントの登録は無効になっています。",
    handlerNotFoundError:
      "現在の手順は、このバージョンのアプリケーションでは対応していません。しばらくしてからもう一度お試しいただくか、問題が続く場合はサポートにお問い合わせください。",
  },
  flowErrors: {
    technical_error:
      "技術的なエラーが発生しました。しばらくしてからもう一度お試しください。",
    request_timeout:
      "リクエストがタイムアウトしました。もう一度お試しください。",
    flow_expired_error:
      "セッションの有効期限が切れました。ボタンをクリックして、最初からやり直してください。",
    value_invalid_error: "入力された値が正しくありません。",
    otp_code_invalid: "入力された OTP コードが正しくありません。",
    otp_code_already_used: "この OTP コードはすでに使われています。",
    passcode_invalid: "入力されたパスコードが正しくありません。",
    passkey_invalid: "このパスキーはもう使えません。",
    passcode_max_attempts_reached:
      "パスコードの入力を間違えた回数が多すぎます。新しいコードを申請してください。",
    rate_limit_exceeded:
      "リクエストが多すぎます。しばらく待ってから、もう一度操作してください。",
    unknown_username_error: "このユーザー名は登録されていません。",
    unknown_email_error: "このメールアドレスは登録されていません。",
    username_already_exists: "このユーザー名はすでに使われています。",
    invalid_username_error:
      "ユーザー名には、英字・数字・アンダースコアだけを使えます。",
    email_already_exists: "このメールアドレスはすでに使われています。",
    not_found: "リクエストされたリソースが見つかりません。",
    operation_not_permitted_error: "この操作は許可されていません。",
    flow_discontinuity_error:
      "ユーザーの設定またはプロバイダーの構成により、手続きを続けられません。",
    form_data_invalid_error: "送信されたフォームの内容に誤りがあります。",
    unauthorized:
      "セッションの有効期限が切れました。もう一度ログインしてください。",
    value_missing_error: "値が入力されていません。",
    value_too_long_error: "値が長すぎます。",
    value_too_short_error: "値が短すぎます。",
    webauthn_credential_invalid_mfa_only:
      "この認証情報は、2つ目の要素のセキュリティキーとしてのみ使えます。",
    webauthn_credential_already_exists:
      "リクエストがタイムアウトしたか、取り消されたか、デバイスがすでに登録されています。もう一度お試しいただくか、別のデバイスをお使いください。",
    platform_authenticator_required:
      "このアカウントはデバイス内蔵の認証機能を使う設定になっていますが、今お使いのデバイスまたはブラウザはこの機能に対応していません。対応しているデバイスまたはブラウザでもう一度お試しください。",
    third_party_access_denied:
      "アクセスが拒否されました。ユーザーがリクエストを取り消したか、プロバイダーがほかの理由でアクセスを拒否しました。",
  },
};
