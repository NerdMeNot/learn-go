let timeout = 0;

// "init": set up the configuration before anything else uses it.
{
  timeout = 5;
}

class Client {
  constructor(public timeout: number) {}
}

// client is made from the configuration.
const client = new Client(timeout);

console.log(`client timeout: ${client.timeout}s`);
