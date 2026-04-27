defmodule SSE.Application do
  # See https://hexdocs.pm/elixir/Application.html
  # for more information on OTP Applications
  @moduledoc false
  use Application
  require Logger

  @impl true
  def start(_type, _args) do
    children = [
      {Plug.Cowboy, scheme: :http, plug: SSE.Router, options: [port: 5678]}
    ]

    opts = [strategy: :one_for_one, name: SSE.Supervisor]
    Logger.info("Starting application...")

    Supervisor.start_link(children, opts)
  end
end
