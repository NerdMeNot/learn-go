import logging
import sys

logging.basicConfig(stream=sys.stdout, level=logging.INFO, format="level=%(levelname)s msg=%(message)s")
log = logging.getLogger(__name__)


class ConfigError(Exception):
    pass


def load_config(path: str) -> bytes:
    try:
        with open(path, "rb") as f:
            return f.read()
    except FileNotFoundError:
        raise  # the caller handles "not there"
    except OSError as e:
        raise ConfigError(f"load config: {e}") from e


try:
    data = load_config("app.json")
except FileNotFoundError as e:
    # logging is not structured by default: the values go into the message.
    log.warning("using default config err=%r", f"load config: {e}")
    data = b"{}"
log.info("started config_bytes=%d port=%d", len(data), 8080)
