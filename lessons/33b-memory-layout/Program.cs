using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

Console.WriteLine($"Loose: {Unsafe.SizeOf<Loose>()} bytes (sequential, the default for a struct)");
Console.WriteLine($"Tight: {Unsafe.SizeOf<Tight>()} bytes");
Console.WriteLine($"Loose with LayoutKind.Auto: {Unsafe.SizeOf<LooseAuto>()} bytes (the runtime reorders)");

struct Loose { public bool Active; public long Id; public bool Admin; }
struct Tight { public long Id; public bool Active; public bool Admin; }
[StructLayout(LayoutKind.Auto)]
struct LooseAuto { public bool Active; public long Id; public bool Admin; }
