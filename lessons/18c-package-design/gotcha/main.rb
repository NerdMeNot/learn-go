$timeout = 0

# "init": set up the configuration before anything else uses it.
$timeout = 5

Client = Struct.new(:timeout)

# client is made from the configuration.
CLIENT = Client.new($timeout)

puts "client timeout: #{CLIENT.timeout}s"
