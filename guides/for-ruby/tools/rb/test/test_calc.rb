require "minitest/autorun"
require_relative "../calc"

class TestAdd < Minitest::Test
  def test_add
    assert_equal 5, add(2, 3)
  end
end
