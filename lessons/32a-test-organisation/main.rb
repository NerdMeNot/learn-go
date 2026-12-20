ENV["SEED"] = "1" # minitest runs tests in a random order; fix it so this output repeats
require "minitest/autorun"
require "tmpdir"
require "fileutils"

def load_config(path)
  File.readlines(path, chomp: true).each_with_object({}) do |raw, cfg|
    line = raw.strip
    next if line.empty? || line.start_with?("#")
    k, sep, v = line.partition("=")
    raise ArgumentError, "#{path}: no = in #{line.inspect}" if sep.empty?
    cfg[k.strip] = v.strip
  end
end

class LoadConfigTest < Minitest::Test
  def setup
    @dir = Dir.mktmpdir
  end

  def teardown
    FileUtils.remove_entry(@dir)
  end

  def test_load_config
    path = File.join(@dir, "app.conf")
    File.write(path, "# shop settings\nport = 8080\nname = shop\n")
    assert_equal({ "port" => "8080", "name" => "shop" }, load_config(path))
  end

  def test_missing
    assert_raises(Errno::ENOENT) { load_config(File.join(@dir, "missing.conf")) }
  end
end
