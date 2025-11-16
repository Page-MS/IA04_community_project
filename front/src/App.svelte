<script lang="ts">
  const LIMIT = 3;
  class Messages {
    messages: unknown[] = $state([])

    add(msg: unknown) {
      if (this.messages.length >= LIMIT) {
        this.messages.shift();
      }
      this.messages.push(msg);
    }
  }
  const mesgC = new Messages();
  
  const stream = new EventSource("http://localhost:4444/simu-state");
  stream.onmessage = (e) => {
    const data = JSON.parse(e.data);
    console.log("Tick:", data);
    mesgC.add(data);
  };
</script>

<main class="text-gray-300">
  <h2 class="text-xl">Messages :</h2>
  {#each mesgC.messages as msg }
    <div>{msg.time}</div>
  {/each}
</main>
