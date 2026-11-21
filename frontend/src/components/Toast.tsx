import { useState } from "react";
import Alert from "@mui/material/Alert";
import Snackbar from "@mui/material/Snackbar";

type Props = {
  message: string;
  severity?: "success" | "error" | "info" | "warning";
};

export default function Toast(props: Props) {
  const [open, setOpen] = useState(true);

  return (
    <Snackbar
      anchorOrigin={{ vertical: "top", horizontal: "center" }}
      open={open}
      autoHideDuration={4000}
      onClose={() => setOpen(false)}
    >
      <Alert severity={props.severity ?? "success"} sx={{ width: "100%" }}>
        {props.message}
      </Alert>
    </Snackbar>
  );
}
