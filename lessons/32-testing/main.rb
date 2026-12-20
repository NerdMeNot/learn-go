ENV["SEED"] = "1" # minitest runs tests in a random order; fix it so this output repeats
require "minitest/autorun"

def slug(title)
  title.downcase.scan(/[[:alnum:]]+/).join("-")
end

class SlugTest < Minitest::Test
  CASES = [
    ["simple", "Hello, World!", "hello-world"],
    ["extra spaces", "  Go   testing  ", "go-testing"],
    ["accents", "Café Crème", "café-crème"],
    ["empty", "", ""],
  ]

  def test_slug
    CASES.each do |name, given, want|
      assert_equal want, slug(given), name
    end
  end
end
