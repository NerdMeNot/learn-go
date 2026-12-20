static int Run()
{
    Console.WriteLine("tests ran");
    return 0;
}

Console.WriteLine("setup");
try
{
    Environment.Exit(Run());
}
finally
{
    Console.WriteLine("teardown");
}
