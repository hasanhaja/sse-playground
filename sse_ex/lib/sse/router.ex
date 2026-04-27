defmodule SSE.Router do
  use Plug.Router

  plug :match
  plug :dispatch

  get "/" do
    page = EEx.eval_file("templates/index.html")

    conn
    |> put_resp_content_type("text/html")
    |> send_resp(200, page)
  end

  defp send_chunk(conn, message) do
    {:ok, conn} =
      conn
      |> chunk("data: #{message}\n\n")

    conn
  end

  defp stream_loop(conn, count, delay \\ 1000) do
    conn = conn |> send_chunk(count)
    Process.sleep(delay)
    conn |> stream_loop(count + 1)
  end

  get "/sse" do
    conn
    |> put_resp_content_type("text/event-stream")
    |> put_resp_header("Cache-Control", "no-cache")
    |> put_resp_header("Connection", "keep-alive")
    |> send_chunked(200)
    |> stream_loop(1, 3000)
  end

  match _ do
    send_resp(conn, 404, "Oops!")
  end
end
