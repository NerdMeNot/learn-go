path = ["home", "ana"]
path << "docs"

photos = path + ["photos"] # + makes a new array
music = path + ["music"]

puts "photos: [#{photos.join(" ")}]"
puts "music: [#{music.join(" ")}]"
