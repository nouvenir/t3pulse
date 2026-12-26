<script setup>
import AgentSetup from './.vitepress/theme/AgentSetup.vue'
</script>

<main class="landing">

<div class="intro">

<div class="pitch">

**T3 Code notifications**

# Know when T3 Code *needs you.*

Step away from your computer. Get a phone alert when a run needs approval, asks a question, finishes or fails.

<AgentSetup />

<div class="actions">

[Quick start](quick-start.md) · [Documentation](documentation.md)

</div>

macOS and Linux · ntfy for iPhone and Android

</div>

<figure>

![Minimal shows “Approval needed”. Detailed shows “my-website · Codex” and “Approval needed · Add dark mode”.](assets/notification-examples.png)

<figcaption>

The same approval request in two modes. **Minimal** (left) shows only the event. [**Detailed**](configuration.md#choose-lock-screen-content) (right) adds the project (`my-website`), provider (`Codex`), and thread title (`Add dark mode`).

</figcaption>

</figure>

</div>

<div class="benefits">

<div>

## Away from your desk?

Get an alert when a run needs approval. With detailed alerts, open the thread on your paired phone and decide in T3 Code.

[Open a thread from an alert](threads.md)

</div>

<div>

## Too many notifications?

Get alerts only for approvals and questions. If you also want to hear about failures, keep those on.

[Choose when to get alerts](preferences.md)

</div>

<div>

## Multiple projects?

Follow Portal while your teammate follows Website. Each of you gets alerts for the projects you pick.

[Follow individual projects](projects.md)

</div>

</div>

<div class="showcase">

<div>

## Add a project from your phone

Open the project directory in ntfy. Tap **Portal** to copy its topic on iPhone, or tap **Subscribe** on Android.

The directory requires a [protected setup](self-hosting.md) on your own ntfy server. T3 Code can stay private.

[Set up the project directory](projects.md#enable-the-project-directory)

</div>

![Copy a project topic on iPhone or subscribe from the Android directory](assets/ntfy-directory.png)

</div>

</main>
