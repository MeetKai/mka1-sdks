# CreateAgentRequestComputerOwner

Whose persistent computer this agent's shell uses. caller (the default) is the computer of whoever runs the agent. agent gives the agent one computer of its own, kept across all its runs whoever starts them: runs execute as the account that turned this on (shown in computer_run_as) with the end user agent:<agent id>, and record who started them in triggered_by. Saving agent again keeps the existing account, because another account would reach a different, empty computer; set caller and then agent to change it. Cannot be turned on while acting on behalf of an end user. Not part of the versioned configuration. Because such runs read the agent's skills as agent:<agent id>, a save that attaches an uploaded skill (skill_reference) to an agent with its own computer, or turns this on for an agent that has one, shares that skill with the agent read-only, as the caller: only the skill's owner or an admin of its organization can, and otherwise the save is refused with 422 and error code agent_skill_share_forbidden, with nothing saved. A save that detaches a skill, or sets caller, takes the agent's share away when the caller may.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.CreateAgentRequestComputerOwnerCaller
```


## Values

| Name                                    | Value                                   |
| --------------------------------------- | --------------------------------------- |
| `CreateAgentRequestComputerOwnerCaller` | caller                                  |
| `CreateAgentRequestComputerOwnerAgent`  | agent                                   |