import Box from "@mui/material/Box";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

// idについては、numberに切り替えても良いかもしれません。
type Props = {
  id: string;
  placeholder: string;
  title: string;
  isShowTitle: boolean;
};

export default function Input({ id, placeholder, title, isShowTitle }: Props) {
  return (
    <Box sx={{ margin: "auto", width: "200px" }}>
      {isShowTitle && (
        <Typography align="left" sx={{ fontSize: 14, fontWeight: "bold" }}>
          {title}
        </Typography>
      )}
      <Box component="form" noValidate autoComplete="off">
        <TextField id={id} placeholder={placeholder} variant="outlined" />
      </Box>
    </Box>
  );
}
