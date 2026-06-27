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

export default function Input(props: Props) {
  return (
    <Box sx={{ margin: "auto", width: "200px" }}>
      {props.isShowTitle && (
        <Typography align="left" sx={{ fontSize: 14, fontWeight: "bold" }}>
          {props.title}
        </Typography>
      )}
      <Box component="form" noValidate autoComplete="off">
        <TextField
          id={props.id}
          placeholder={props.placeholder}
          variant="outlined"
        />
      </Box>
    </Box>
  );
}
