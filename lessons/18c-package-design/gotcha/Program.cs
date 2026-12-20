Console.WriteLine($"client timeout: {Config.Client.Timeout}s");

static class Config
{
    public static int Timeout;

    // "init": set up the configuration before anything else uses it.
    static Config()
    {
        Timeout = 5;
    }

    // Client is made from the configuration.
    public static readonly Client Client = new Client(Timeout);
}

record Client(int Timeout);
