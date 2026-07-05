import MuiButton from "@mui/material/Button";

type ButtonProps = {
  children: React.ReactNode; //React.ReactNodeは「Reactが秒ができるものすべて」という意味
  color?: "error";
  type?: "primary" | "secondary";
  variant?: "text" | "outlined" | "contained";
  size?: "small" | "medium" | "large";
  onClick?: () => void;
};

const Button = ({
  children,
  color,
  type,
  variant,
  size,
  ...props
}: ButtonProps) => {
  const resolveColor =
    type === "primary"
      ? "primary"
      : type === "secondary"
        ? "secondary"
        : (color ?? "primary"); //ピンク(primary⇒type)、白(secondary⇒type)、赤(error⇒color)

  return (
    <MuiButton
      variant={variant}
      color={resolveColor}
      size={size}
      onClick={props.onClick}
      sx={{
        ...(type === "secondary" &&
          variant === "outlined" && {
            color: "#000",
            borderColor: "#000",
            "&.MuiButton-outlined": {
              borderColor: "#000",
            },
            "&.MuiButton-outlinedSecondary": {
              borderColor: "#000",
            },
            "&:hover": {
              borderColor: "#000",
            },
          }),
      }}
    >
      {children}
    </MuiButton>
  );
};

export default Button;
