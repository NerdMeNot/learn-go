module gohelp

go 1.27

// fakeclaude is only imported by tests (the stand-in model server). The program itself uses the standard library only.
require fakeclaude v0.0.0

replace fakeclaude => ../fakeclaude
