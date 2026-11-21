import Card from "@mui/material/Card";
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
    <Card sx={{ maxWidth: 200, flexShrink: 0, mr: "auto", ml: "auto" }}>
      <CardActionArea>
        <CardMedia
          sx={{
            height: 200,
            width: 150,
            position: "relative",
            display: "grid",
            gridTempleteColumns: "repeat(2, 1fr)",
          }}
          image={props.goodImageUrl}
          title={props.goodName}
        />
        <Typography
          sx={{
            WebkitLineClamp: 2,
            WebkitBoxOrient: "vertical",
            overflow: "hidden",
            textAlign: "left",
          }}
          variant="body2"
          component="div"
        >
          {props.goodName}
        </Typography>
        <Typography sx={{ textAlign: "left" }} variant="body1" component="div">
          {props.goodPrice}円
        </Typography>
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
        display: "grid",
        gridTemplateColumns: "1fr 1fr",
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
