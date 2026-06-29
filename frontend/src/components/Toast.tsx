import Snackbar from "@mui/material/Snackbar";

type Props = {
  message: string;
  open: boolean;
  onClose: () => void;
};

export default function Toast({
  message = "通知",
  open = true,
  onClose = () => {},
}: Props) {
  return (
    <Snackbar
      anchorOrigin={{ vertical: "top", horizontal: "center" }}
      open={open}
      onClose={onClose}
      message={message}
      autoHideDuration={1500}
    />
  );
}
