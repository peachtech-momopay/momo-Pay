import Snackbar from "@mui/material/Snackbar";
import Alert from "@mui/material/Alert";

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
  const width = "80%";
  return (
    <Snackbar
      anchorOrigin={{ vertical: "top", horizontal: "center" }}
      open={open}
      onClose={onClose}
      sx={{ width: width }}
      autoHideDuration={1500}
    >
      <Alert sx={{ width: width }}>{message}</Alert>
    </Snackbar>
  );
}
