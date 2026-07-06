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
          sx={{ height: 150, width: 150, position: "relative" }}
          image="https://picsum.photos/seed/anything/400/300"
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
              Nintendo Switch 2 Proコントローラー 限定カラー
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
