import { IconProps } from "./Icon";
import cx from "classnames";
import styles from "./styles.sass";

const AnyOAuth = ({ size, secondary, disabled }: IconProps) => {
  return (
    <svg
      id="icon-anyoauth"
      xmlns="http://www.w3.org/2000/svg"
      fill="#fff"
      viewBox="0 0 24 24"
      width={size}
      height={size}
      className={cx(
        styles.icon,
        secondary && styles.secondary,
        disabled && styles.disabled,
      )}
    >
      <path d="M12.65 10A5.99 5.99 0 0 0 7 6c-3.31 0-6 2.69-6 6s2.69 6 6 6a5.99 5.99 0 0 0 5.65-4H17v4h4v-4h2v-4H12.65zM7 14c-1.1 0-2-.9-2-2s.9-2 2-2 2 .9 2 2-.9 2-2 2z" />
    </svg>
  );
};

export default AnyOAuth;
