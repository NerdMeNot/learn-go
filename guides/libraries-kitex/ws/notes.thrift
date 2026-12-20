namespace go notes

struct GetRequest {
  1: i64 id
}

struct Note {
  1: i64 id
  2: string text
}

service NoteService {
  Note Get(1: GetRequest req)
}
