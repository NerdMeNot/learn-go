const path: string[] = ["home", "ana"];
path.push("docs");

const photos = [...path, "photos"]; // a new array
const music = [...path, "music"];

console.log(`photos: [${photos.join(" ")}]`);
console.log(`music: [${music.join(" ")}]`);
