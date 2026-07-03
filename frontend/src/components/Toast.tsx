import { useState } from "react";
import Alert from "@mui/material/Alert";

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
    >
      <Alert severity={props.severity ?? "success"} sx={{ width: "100%" }}>
        {props.message}
      </Alert>
    </Snackbar>
  );
}
