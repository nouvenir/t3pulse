# t3pulse notifications

t3pulse connects T3 Code activity to the alerts people subscribe to in ntfy.

## Language

**Single-topic routing**:
One subscription covers all included projects. Subscribers receive alerts without a **Project directory**.
_Avoid_: Simple mode

**Per-project routing**:
Subscribers choose which projects to follow by subscribing to individual **Project topics**.
_Avoid_: Advanced mode

**Project topic**:
The ntfy topic assigned to one T3 Code project. It stays with the project when the project changes names.

**Project directory**:
The list of active, included projects and their **Project topics**.
_Avoid_: Workspace directory, project folder

**Scratch**:
The shared T3 Code workspace for threads outside ordinary projects. Everyone subscribed to Scratch alerts can receive updates from any of its threads.

**System alert**:
A notice about the bridge itself, such as a loss of access to T3 Code. It is independent of the **Notification preference** for thread events.

**Notification preference**:
The set of thread events that qualify for an alert. A subscription determines which published alerts reach a device.
_Avoid_: Device mute

**Content level**:
The amount of context a thread alert reveals. Minimal gives the event type alone. Detailed adds the project, agent, thread title and a thread link when available.

**Publish acknowledgement**:
Confirmation from ntfy that it accepted a message. A phone can still be offline when the publisher receives this confirmation.

**Phone delivery**:
An alert reaching the intended phone. For a lock-screen test, the alert must appear while the phone is locked, before the user opens ntfy.

**Message source**:
The kind of client or service that submitted a message. A thread can contain messages from several sources.

**Thread presence**:
Whether a particular person is viewing a thread on a particular device when an alert is due.
_Avoid_: Message source, last visit
