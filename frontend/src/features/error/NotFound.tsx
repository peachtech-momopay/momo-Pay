import { useNavigate } from "react-router-dom";
import { Box, Stack, Typography } from "@mui/material";
import Button from "../../components/Button";
import Card from "../../components/Card";
import Logo from "../../components/Logo";

const NotFound = () => {
  const navigate = useNavigate();

  return (
    <Box
      component="main"
      sx={{ width: "100%", maxWidth: 480, mx: "auto", px: 2, py: 5, boxSizing: "border-box" }}
    >
      <Stack spacing={3.5} sx={{ alignItems: "center" }}>
        <Logo height={44} />
        <Box sx={{ width: "100%" }}>
          <Card padding={3}>
            <Stack spacing={2} sx={{ textAlign: "center" }}>
              <Typography sx={{ fontSize: 44, fontWeight: 700, color: "primary.main" }}>
                404
              </Typography>
              <Typography component="h1" sx={{ fontSize: 20, fontWeight: 700 }}>
                ページが見つかりません
              </Typography>
              <Button size="large" fullWidth onClick={() => navigate("/")}>
                ホームに戻る
              </Button>
            </Stack>
          </Card>
        </Box>
      </Stack>
    </Box>
  );
};

export default NotFound;
