package constants

// AgentRegistryDeprecationMessage is the deprecation message for resources built on the Microsoft Graph beta
// /agentRegistry APIs (agentInstance, agentCardManifest, agentCollection). Microsoft deprecated these APIs in April
// 2026 in favour of the Agent Registry APIs powered by Microsoft Agent 365. On 2026-12-01 every /agentRegistry route in
// the acceptance tenant returned 502 UnknownError, and the Agent 365 Graph APIs require an Agent 365 license.
const AgentRegistryDeprecationMessage = "This resource uses the Microsoft Graph beta Agent Registry APIs (/agentRegistry), which Microsoft has deprecated in favour of the Agent Registry APIs powered by Microsoft Agent 365. " +
	"Microsoft Graph may reject or fail these requests, and this resource will be removed in a future major release. " +
	"See https://learn.microsoft.com/en-us/entra/agent-id/agent-registry-convergence."
