import { CircularProgress, Stack } from "@mui/material";

const LoadingSpinner = () => {
  return (
    <Stack sx={{ alignItems: "center", py: 8 }}>
      <CircularProgress aria-label="読み込んでいます" />
    </Stack>
  );
};

export default LoadingSpinner;
