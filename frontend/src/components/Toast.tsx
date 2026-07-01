import { useEffect, useState } from "react";
import Snackbar from "@mui/material/Snackbar";
import Alert from "@mui/material/Alert";

type Props = {
  message: string;
  severity?: "success" | "error" | "info" | "warning";
};

export default function Toast(props: Props) {
  const [open, setOpen] = useState(true);

  useEffect(() => {
    setTimeout(() => {
      setOpen(false);
    }, 4000);
  }, []);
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
