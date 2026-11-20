import Button from "@mui/material/Button";
import Stack from "@mui/material/Stack";

const Buttons = () => {
  return (
    <Stack direction="row" spacing={2}>
      <Button variant="contained" href="#contained-buttons">
        Link
      </Button>
    </Stack>
  );
};

export default Buttons;
