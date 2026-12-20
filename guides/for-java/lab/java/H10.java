// A Java String is UTF-16: length() and charAt() count 16-bit units.
void main() {
    var s = "héllo";
    IO.println(s.length());
    IO.println(s.charAt(1));
    IO.println(s.substring(0, 2));
    IO.println("😀".length());
}
