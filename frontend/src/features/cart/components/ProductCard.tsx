import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import CardMedia from "@mui/material/CardMedia";
import Typography from "@mui/material/Typography";
import CardActionArea from "@mui/material/CardActionArea";
import Box from "@mui/material/Box";

function ProductCard() {
  return (
    <Card sx={{ maxWidth: 200, flexShrink: 0 }}>
      <CardActionArea>
        <CardMedia
          sx={{ height: 100, width: 100, position: "relative" }}
          image="https://picsum.photos/seed/anything/400/300"
          title="green iguana"
        >
          <CardContent sx={{ position: "absolute", bottom: -30, left: 0 }}>
            <Typography gutterBottom variant="subtitle1" component="div">
              Lizard
            </Typography>
          </CardContent>
        </CardMedia>
      </CardActionArea>
    </Card>
  );
}

export default function MediaCard() {
  return (
    <Box
      sx={{
        display: "flex",
        overflowX: "scroll",
        gap: 1.5,
      }}
    >
      <ProductCard />
      <ProductCard />
      <ProductCard />
      <ProductCard />
      <ProductCard />
    </Box>
  );
}
