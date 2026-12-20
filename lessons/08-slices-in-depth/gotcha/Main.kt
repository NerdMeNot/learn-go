fun main() {
    val path = mutableListOf("home", "ana")
    path.add("docs")

    val photos = path + "photos" // + makes a new list
    val music = path + "music"

    println("photos: [${photos.joinToString(" ")}]")
    println("music: [${music.joinToString(" ")}]")
}
