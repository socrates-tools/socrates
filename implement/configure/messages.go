package configure

const (
	toolName       = "socrates implement"
	menuCommand    = "socrates implement configure"
	readingCommand = "socrates implement config"

	readFromNowOn = "Every socrates implement command started from now on reads it."

	definitionRewritten                  = "The agent definition at %s now runs on %s at %s effort, and the next implementer spawned uses it."
	codexRoleRewritten                   = "The Codex role at %s now runs on %s at %s effort, and the next implementer spawned uses it."
	codexRoleRewrittenOnTheSessionsModel = "The Codex role at %s now runs on the Codex session's own model at %s effort, and the next implementer spawned uses it."
	codexRoleNotInstalled                = "No Codex role is installed yet: run socrates implement skill to write it with the model and effort set here."
	definitionNotInstalled               = "No agent definition is installed yet: run socrates implement skill to write it with the model and effort set here."

	advisorDefinitionRewritten    = "The advisor's agent definition at %s now runs on %s at %s effort, and the next advisor started uses it."
	advisorCodexRoleRewritten     = "The advisor's Codex role at %s now runs on %s at %s effort, and the next advisor started uses it."
	advisorCodexRoleNotInstalled  = "No advisor Codex role is installed yet: run socrates implement skill to write it with the model and effort set here."
	advisorDefinitionNotInstalled = "No advisor agent definition is installed yet: run socrates implement skill to write it with the model and effort set here."
)
