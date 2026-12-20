require "logger"

logger = Logger.new($stdout)
logger.formatter = proc { |sev, _time, _prog, msg| "level=#{sev} msg=#{msg}\n" }
user = "ana"
logger.info(format("user %s logged in", user))
