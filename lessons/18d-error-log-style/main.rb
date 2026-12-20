require "logger"

logger = Logger.new($stdout)
logger.formatter = proc { |sev, _time, _prog, msg| "level=#{sev} msg=#{msg}\n" }

def load_config(path)
  File.binread(path)
rescue Errno::ENOENT
  raise # the caller handles "not there"
end

begin
  data = load_config("app.json")
rescue Errno::ENOENT => e
  logger.warn("using default config err=#{"load config: #{e.message}".inspect}")
  data = "{}"
end
logger.info("started config_bytes=#{data.bytesize} port=8080")
