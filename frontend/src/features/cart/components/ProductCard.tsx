import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import CardMedia from "@mui/material/CardMedia";
import Typography from "@mui/material/Typography";
import CardActionArea from "@mui/material/CardActionArea";
import Box from "@mui/material/Box";

type Props = {
  goodName: string;
  goodImageUrl: string;
  goodPrice: number;
};

function ProductCard(props: Props) {
  return (
    <Card sx={{ maxWidth: 200, flexShrink: 0 }}>
      <CardActionArea>
        <CardMedia
          sx={{ height: 150, width: 150, position: "relative" }}
          image={props.goodImageUrl}
          title={props.goodName}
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
              width: 2 / 3,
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
            <Typography>{props.goodPrice}円</Typography>
          </CardContent>
        </CardMedia>
      </CardActionArea>
    </Card>
  );
}

export default function MediaCard() {
  const goodsList = [
    {
      id: 1,
      goodName: "ハンバーガー",
      goodImageUrl: "https://picsum.photos/200/300",
      goodPrice: 100,
    },
    {
      id: 2,
      goodName: "サンドイッチ",
      goodImageUrl: "https://picsum.photos/200/300",
      goodPrice: 100,
    },
    {
      id: 3,
      goodName: "寿司",
      goodImageUrl: "https://picsum.photos/200/300",
      goodPrice: 100,
    },
    {
      id: 4,
      goodName: "ケーキ",
      goodImageUrl: "https://picsum.photos/200/300",
      goodPrice: 100,
    },
    {
      id: 5,
      goodName: "ドーナツ",
      goodImageUrl: "https://picsum.photos/200/300",
      goodPrice: 100,
    },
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
        <ProductCard
          key={good.id}
          goodName={good.goodName}
          goodImageUrl={good.goodImageUrl}
          goodPrice={good.goodPrice}
        ></ProductCard>
      ))}
    </Box>
  );
}
