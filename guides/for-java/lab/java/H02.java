// A failure is thrown; if nobody catches it, the program stops.
void main() {
    try {
        int port = Integer.parseInt("80a");
        IO.println("listening on port " + port);
    } catch (NumberFormatException e) {
        IO.println("bad port: " + e.getMessage());
    }
}
