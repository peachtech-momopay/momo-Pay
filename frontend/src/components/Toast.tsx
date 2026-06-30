import { useSnackbar } from "notistack";
import { useEffect } from "react";

type Props = {
  message?: string;
  variant?: "success" | "warning" | "error" | "info";
};

export default function Toast(props: Props) {
  const { enqueueSnackbar } = useSnackbar();
  useEffect(() => {
    enqueueSnackbar(props.message ?? "通知", {
      variant: props.variant ?? "success",
      anchorOrigin: { vertical: "top", horizontal: "center" },
      autoHideDuration: 4000,
      style: {
        width: "80%",
      },
    });
  }, []);
  return null;
}
