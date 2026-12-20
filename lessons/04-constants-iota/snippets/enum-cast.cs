var d = (Weekday)7; // any int converts to an enum
Console.WriteLine($"d: {d}, defined: {Enum.IsDefined(d)}");

enum Weekday { Sunday, Monday, Tuesday, Wednesday, Thursday, Friday, Saturday }
