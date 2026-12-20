// A field that holds a map is made with the object.
class WordCount {
    Map<String, Integer> counts = new HashMap<>();

    void add(String w) {
        counts.merge(w, 1, Integer::sum);
    }
}

void main() {
    var wc = new WordCount();
    for (var w : "the cat the hat".split(" ")) {
        wc.add(w);
    }
    IO.println(wc.counts.get("the"));
}
