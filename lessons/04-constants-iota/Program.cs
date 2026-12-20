const string Greeting = "hello";
const int MaxRetries = 3;
const int KB = 1 << 10;
const int MB = 1 << 20;
const int GB = 1 << 30;

Console.WriteLine($"{Greeting} - retries: {MaxRetries}");
Console.WriteLine($"Sunday: {(int)Weekday.Sunday} Tuesday: {(int)Weekday.Tuesday}");
Console.WriteLine($"KB: {KB} MB: {MB} GB: {GB}");

enum Weekday { Sunday, Monday, Tuesday } // numbered from 0, like iota
