import { useSnackbar } from "notistack";

type Props = {
  message: string;
};

export default function Toast({ message = "通知" }: Props) {
  const { enqueueSnackbar } = useSnackbar();
  return enqueueSnackbar(message, {
    variant: "success",
    anchorOrigin: { vertical: "top", horizontal: "center" },
    autoHideDuration: 4000,
    style: {
      width: "100%",
    },
  });
}
