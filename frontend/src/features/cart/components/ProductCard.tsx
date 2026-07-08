import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import CardMedia from "@mui/material/CardMedia";
import Typography from "@mui/material/Typography";
import CardActionArea from "@mui/material/CardActionArea";
import Box from "@mui/material/Box";

type Props = {
  goodName: string;
};

function ProductCard(props: Props) {
  return (
    <Card sx={{ maxWidth: 200, flexShrink: 0 }}>
      <CardActionArea>
        <CardMedia
          sx={{ height: 150, width: 150, position: "relative" }}
          image="https://picsum.photos/id/237/200/300"
          title="green iguana"
        >
          <CardContent
            sx={{
              backgroundColor: "rgba(255, 255, 255,0.5)",
              position: "absolute",
              bottom: 0,
              left: 0,
              padding: "4px 8px",
              "&:last-child": {
                paddingBottom: "0px",
              },
              height: "auto",
              width: "auto",
              maxHeight: 50,
            }}
          >
            <Typography
              sx={{
                display: "-webkit-box",
                WebkitLineClamp: 2,
                WebkitBoxOrient: "vertical",
                overflow: "hidden",
              }}
              variant="subtitle1"
              component="div"
            >
              {props.goodName}
            </Typography>
          </CardContent>
        </CardMedia>
      </CardActionArea>
    </Card>
  );
}

export default function MediaCard() {
  const goodsList = [
    { id: 1, goodName: "ハンバーガー" },
    { id: 2, goodName: "サンドイッチ" },
    { id: 3, goodName: "寿司" },
    { id: 4, goodName: "ケーキ" },
    { id: 5, goodName: "ドーナツ" },
  ];
  return (
    <Box
      sx={{
        display: "flex",
        overflowX: "scroll",
        gap: 1.5,
      }}
    >
      {goodsList.map((good) => (
        <ProductCard key={good.id} goodName={good.goodName}></ProductCard>
      ))}
    </Box>
  );
}
