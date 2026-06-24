import Box from "@mui/material/Box";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";

// idについては、numberに切り替えても良いかもしれません。
type Props = {
  id: string;
  label: string;
  title: string;
  isShowTitle: boolean;
};

export default function Input({ id, label, title, isShowTitle }: Props) {
  return (
    <Box sx={{ margin: "auto", width: "200px" }}>
      {isShowTitle && <Typography align="left">{title}</Typography>}
      {/* 背景がピンク色なのは特に意味がありません。ただ見やすさで選ばれています。 */}
      {/* noValidateで、ブラウザから入力ミスを指摘されることを防いでいます。 */}
      <Box
        component="form"
        sx={{ backgroundColor: "Pink" }}
        noValidate
        autoComplete="off"
      >
        <TextField id={id} label={label} variant="outlined" />
      </Box>
    </Box>
  );
}
