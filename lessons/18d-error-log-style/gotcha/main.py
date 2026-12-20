import logging
import sys

logging.basicConfig(stream=sys.stdout, level=logging.INFO, format="level=%(levelname)s msg=%(message)s")
user = "ana"
# logging formats %-style arguments into the message, lazily.
logging.info("user %s logged in", user)
