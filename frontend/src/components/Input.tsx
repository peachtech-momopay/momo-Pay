import Box from "@mui/material/Box";
import TextField from "@mui/material/TextField";

const boxStyle = {
  "& > :not(style)": { m: 1, width: "25ch" },
};

export default function Input() {
  return (
    <Box component="form" sx={boxStyle} noValidate autoComplete="off">
      <TextField id="outlined-basic" label="入力欄" variant="outlined" />
    </Box>
  );
}
