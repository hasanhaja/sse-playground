package main

import (
	"fmt"
	"html/template"
	"net/http"
	"time"
)

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	} 

	tmpl := template.Must(template.New("index").Parse(`
  <!DOCTYPE html>
  <html>
    <head>
      <title>Todos</title>
    </head>
    <body>
      <main>
        <h1>Todos</h1>
        <section>
					<h2>Messages from the server</h2>
        	<ul id="messages">
					</ul>
        </section>
      </main>
			<script type="module">
				const messages = document.getElementById("messages");
				
				fetch("/sse")
					.then(response => {
						const reader = response.body.getReader();
						const decoder = new TextDecoder();

						reader.read()
							.then(function process({ done, value }) {
								if (done) {
									console.log("[INFO] Stream complete");
									return;
								}

								const decoded = decoder.decode(value, { stream: true });
								const chunk = (decoded.split("data: ")[1]).trim();
								const message = document.createElement("li");
								message.textContent = chunk;
								messages.prepend(message);

								return reader.read().then(process);
							});
					});
			</script>
    </body>
  </html>
  `))
  tmpl.Execute(w, nil)
}

func handleSse(w http.ResponseWriter, r *http.Request) {	
	// set sse headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// get flusher interface which is required for streaming
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// send events every second
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	count := 1
	// Immediately send first message
	fmt.Fprintf(w, "data: %d\n\n", count)
	count += 1
	flusher.Flush()

	// loop until exit
	for {
		select {
		case <-r.Context().Done():
			// Client disconnected
			return
		case <-ticker.C:
			// Write SSE formatted event
			fmt.Fprintf(w, "data: %d\n\n", count)
			count += 1
			flusher.Flush()
		}
	}
}

func main() {
	mux := http.NewServeMux()	

	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/sse", handleSse)

	err := http.ListenAndServe(":5678", mux)
	if err != nil {
		fmt.Println(err)
	}
}
