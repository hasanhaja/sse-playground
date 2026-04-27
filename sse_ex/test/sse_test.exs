defmodule SSETest do
  use ExUnit.Case
  doctest SSE

  test "greets the world" do
    assert SSE.hello() == :world
  end
end
