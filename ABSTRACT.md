AI agents increasingly write and run code on their own, which means we're executing untrusted programs at a scale and speed that traditional tooling wasn't built for. Containers share a kernel with the host, so isolation is a worry. Serverless functions forget everything between runs. For agents that work in long sessions, like analysing data or building apps, that means slow cold starts and constantly rebuilding state.

Fuze is an experiment in building a lightweight sandbox runtime from scratch to see what an agent-native execution environment needs. We explore three questions:

1. How strongly can we isolate untrusted code without making it slow to start?

2. Can a running environment be frozen and resumed later with its state intact?

3. How cheaply can we spin up many sandboxes at once?

We'll build the runtime, expose it through a simple API/CLI, and measure startup time, resume latency, and density. A demo app will then show the payoff: a session you can leave and return to without losing any work.
