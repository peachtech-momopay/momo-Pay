import Card from "@mui/material/Card";
import CardContent from "@mui/material/CardContent";
import CardMedia from "@mui/material/CardMedia";
import Typography from "@mui/material/Typography";
import CardActionArea from "@mui/material/CardActionArea";
import Box from "@mui/material/Box";

function ProductCard() {
  return (
    <Card sx={{ maxWidth: 200, display: "flex" }}>
      <CardActionArea>
        <CardMedia
          sx={{ height: 200, width: 200 }}
          image="https://picsum.photos/seed/anything/400/300"
          title="green iguana"
        >
          <CardContent>
            <Typography gutterBottom variant="h5" component="div">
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
        gap: 2,
      }}
    >
      <ProductCard />
      <ProductCard />
      <ProductCard />
    </Box>
  );
}
