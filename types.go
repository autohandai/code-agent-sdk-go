// Package autohand provides a Go SDK for interacting with the Autohand CLI
// through JSON-RPC 2.0 over stdio. It supports streaming events, permission
// management, model switching, and full lifecycle control of agent sessions.
package autohand

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// JSON-RPC 2.0 types
type jsonRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
	ID      int         `json:"id"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
	ID      int             `json:"id"`
}

type jsonRPCNotification struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type jsonRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func (e *jsonRPCError) Error() string {
	return e.Message
}

// transportResponse carries either a JSON-RPC result or error.
type transportResponse struct {
	result json.RawMessage
	err    error
}

// ProviderName represents supported LLM providers.
type ProviderName string

const (
	ProviderAutohandAI ProviderName = "autohandai"
	ProviderAnthropic  ProviderName = "anthropic"
	ProviderOpenRouter ProviderName = "openrouter"
	ProviderOllama     ProviderName = "ollama"
	ProviderLlamacpp   ProviderName = "llamacpp"
	ProviderOpenAI     ProviderName = "openai"
	ProviderMLX        ProviderName = "mlx"
	ProviderLLMGateway ProviderName = "llmgateway"
	ProviderAzure      ProviderName = "azure"
	ProviderZai        ProviderName = "zai"
	ProviderXai        ProviderName = "xai"
	ProviderCerebras   ProviderName = "cerebras"
	ProviderDeepSeek   ProviderName = "deepseek"
	ProviderVertexAI   ProviderName = "vertexai"
	ProviderNvidia     ProviderName = "nvidia"
	ProviderSakana     ProviderName = "sakana"
	ProviderBedrock    ProviderName = "bedrock"
)

// PermissionMode represents CLI-3 permission modes.
type PermissionMode string

const (
	PermissionInteractive  PermissionMode = "interactive"
	PermissionUnrestricted PermissionMode = "unrestricted"
	PermissionRestricted   PermissionMode = "restricted"
	PermissionExternal     PermissionMode = "external"
)

// PermissionDecision represents a permission prompt decision.
type PermissionDecision string

const (
	DecisionAllowOnce          PermissionDecision = "allow_once"
	DecisionDenyOnce           PermissionDecision = "deny_once"
	DecisionAllowSession       PermissionDecision = "allow_session"
	DecisionDenySession        PermissionDecision = "deny_session"
	DecisionAllowAlwaysProject PermissionDecision = "allow_always_project"
	DecisionAllowAlwaysUser    PermissionDecision = "allow_always_user"
	DecisionDenyAlwaysProject  PermissionDecision = "deny_always_project"
	DecisionDenyAlwaysUser     PermissionDecision = "deny_always_user"
	DecisionAlternative        PermissionDecision = "alternative"
)

// DecisionScope is the persistence scope for permission helpers.
type DecisionScope string

const (
	ScopeOnce    DecisionScope = "once"
	ScopeSession DecisionScope = "session"
	ScopeProject DecisionScope = "project"
	ScopeUser    DecisionScope = "user"
)

// Tool enumerates CLI tool names.
type Tool string

const (
	ToolReadFile          Tool = "read_file"
	ToolWriteFile         Tool = "write_file"
	ToolAppendFile        Tool = "append_file"
	ToolApplyPatch        Tool = "apply_patch"
	ToolFind              Tool = "find"
	ToolSearch            Tool = "search"
	ToolSearchReplace     Tool = "search_replace"
	ToolSearchWithContext Tool = "search_with_context"
	ToolSemanticSearch    Tool = "semantic_search"
	ToolListTree          Tool = "list_tree"
	ToolFileStats         Tool = "file_stats"
	ToolCreateDirectory   Tool = "create_directory"
	ToolDeletePath        Tool = "delete_path"
	ToolRenamePath        Tool = "rename_path"
	ToolCopyPath          Tool = "copy_path"
	ToolMultiFileEdit     Tool = "multi_file_edit"
	ToolRunCommand        Tool = "run_command"
	ToolCustomCommand     Tool = "custom_command"
	ToolGitStatus         Tool = "git_status"
	ToolGitDiff           Tool = "git_diff"
	ToolGitDiffRange      Tool = "git_diff_range"
	ToolGitLog            Tool = "git_log"
	ToolGitAdd            Tool = "git_add"
	ToolGitCommit         Tool = "git_commit"
	ToolGitBranch         Tool = "git_branch"
	ToolGitSwitch         Tool = "git_switch"
	ToolGitStash          Tool = "git_stash"
	ToolGitStashList      Tool = "git_stash_list"
	ToolGitStashPop       Tool = "git_stash_pop"
	ToolGitStashApply     Tool = "git_stash_apply"
	ToolGitStashDrop      Tool = "git_stash_drop"
	ToolGitMerge          Tool = "git_merge"
	ToolGitRebase         Tool = "git_rebase"
	ToolGitCherryPick     Tool = "git_cherry_pick"
	ToolGitFetch          Tool = "git_fetch"
	ToolGitPull           Tool = "git_pull"
	ToolGitPush           Tool = "git_push"
	ToolAutoCommit        Tool = "auto_commit"
	ToolGitApplyPatch     Tool = "git_apply_patch"
	ToolGitWorktreeList   Tool = "git_worktree_list"
	ToolGitWorktreeAdd    Tool = "git_worktree_add"
	ToolGitWorktreeRemove Tool = "git_worktree_remove"
	ToolWebSearch         Tool = "web_search"
	ToolNotebookRead      Tool = "notebook_read"
	ToolNotebookEdit      Tool = "notebook_edit"
	ToolAddDependency     Tool = "add_dependency"
	ToolRemoveDependency  Tool = "remove_dependency"
	ToolSaveMemory        Tool = "save_memory"
	ToolRecallMemory      Tool = "recall_memory"
	ToolPlan              Tool = "plan"
	ToolTodoWrite         Tool = "todo_write"
	ToolFormatFile        Tool = "format_file"
	ToolFormatDirectory   Tool = "format_directory"
	ToolListFormatters    Tool = "list_formatters"
)

// Config holds all SDK configuration.
type Config struct {
	CWD     string
	CLIPath string
	Debug   bool
	Timeout int // milliseconds

	Model         string
	FallbackModel string
	MaxTurns      int
	MaxBudgetUSD  float64
	Temperature   float64

	Provider       ProviderName
	APIKey         string
	BaseURL        string
	AutohandAIPlan string
	// RunSettings contains native CLI provider, feature and session-awareness settings for this run only.
	RunSettings map[string]interface{}

	PermissionMode PermissionMode
	Permissions    *PermissionSettings
	Yolo           string
	YoloTimeout    int
	PlanMode       bool

	AutoMode           bool
	Unrestricted       bool
	AutoCommit         bool
	AutoSkill          bool
	Bare               bool
	NoDaemon           bool
	SyncSettings       *bool
	SearchEngine       string
	MaxRequests        uint64
	MaxDurationSeconds uint64
	Profile            string
	SettingOverrides   []string
	AllowedTools       []string
	DisallowedTools    []string
	IdleLogout         *bool

	MaxIterations int
	MaxRuntime    int
	MaxCost       float64

	SysPrompt       string
	AppendSysPrompt string
	Instructions    string

	Skills    []SkillRef
	SkillRefs []SkillRef

	ContextCompact         bool
	NoContextCompact       bool
	MaxTokens              int
	CompressionThreshold   float64
	SummarizationThreshold float64

	// Ephemeral keeps this run out of session history and synchronization.
	Ephemeral bool
	// PersistSession is legacy compatibility; use Ephemeral to disable persistence.
	PersistSession bool
	SessionID      string
	Resume         bool
	Continue       bool
	Fork           bool
	// ForkSession is the explicit source reference. Legacy Fork requires SessionID or SessionPath.
	ForkSession      string
	SessionPath      string
	AutoSaveInterval int

	AgentsMdEnable     bool
	NoAgentsMd         bool
	AgentsMdCreate     bool
	AgentsMdPath       string
	AgentsMdAutoUpdate bool

	AdditionalDirectories  []string
	AddDir                 []string
	ExtraArgs              []string
	DisplayLanguage        string
	SystemPromptFile       string
	AppendSystemPromptFile string
	MCPConfig              string
	Agents                 string
	PluginDir              string
	SkillSources           []string
	InstallMissingSkills   bool
	Features               *FeatureFlagSettings

	Env     map[string]string
	EnvVars map[string]string

	Thinking string
	Effort   string

	MCPServers map[string]MCPServerConfig
	Hooks      *HooksSettings
	Plugins    []string

	OutputFormat string
	AgentsMd     *AgentsMdSettings

	PathToClaudeCodeExecutable string
	SpawnClaudeCodeProcess     *bool
	DebugFile                  string
	StrictMCPConfig            bool
	Betas                      []string
	TaskBudget                 float64

	OpenAIAuthMode     string
	ReasoningEffort    string
	ChatGPTAccessToken string
	ChatGPTAccountID   string

	AzureAuthMethod     string
	AzureTenantID       string
	AzureClientID       string
	AzureClientSecret   string
	AzureResourceName   string
	AzureDeploymentName string
	AzureAPIVersion     string

	Port int

	CanUseTool              func(toolName string) bool
	EnableFileCheckpointing bool
	OnElicitation           func(params interface{}) interface{}
}

// FeatureFlagSettings are applied through autohand.applyFlagSettings at startup.
type FeatureFlagSettings struct {
	Environment         string            `json:"environment,omitempty"`
	RemoteOverrides     map[string]string `json:"remoteOverrides,omitempty"`
	UsageV2             *bool             `json:"usageV2,omitempty"`
	AWSBedrockProvider  *bool             `json:"awsBedrockProvider,omitempty"`
	SlashGoal           *bool             `json:"slashGoal,omitempty"`
	TokenUsageStatus    *bool             `json:"tokenUsageStatus,omitempty"`
	ExperimentalFork    *bool             `json:"experimentalFork,omitempty"`
	ExperimentalClone   *bool             `json:"experimentalClone,omitempty"`
	ExperimentalHandoff *bool             `json:"experimentalHandoff,omitempty"`
}

// PermissionSettings holds fine-grained permission configuration.
type PermissionSettings struct {
	Mode            PermissionMode
	AllowList       []string
	DenyList        []string
	Rules           []PermissionRule
	RememberSession bool
	DenyPatterns    []string
	AllowPatterns   []string
	AvailableTools  []string
	ExcludedTools   []string
	AllPathsAllowed bool
	AllUrlsAllowed  bool
}

// PermissionRule defines a single permission rule.
type PermissionRule struct {
	Tool    string
	Pattern string
	Action  string
}

// SkillRef is a skill reference (name or path).
type SkillRef struct {
	Name  string
	Path  string
	Scope string
}

// SkillSettings holds skill configuration.
type SkillSettings struct {
	AutoSkill      bool
	Skills         []SkillRef
	Sources        []string
	InstallMissing bool
}

// AgentsMdSettings holds AGENTS.md configuration.
type AgentsMdSettings struct {
	Enable             bool
	Enabled            bool
	Create             bool
	CreateDefault      bool
	Path               string
	AutoUpdate         bool
	IncludeTechStack   bool
	IncludeCommands    bool
	IncludeSkills      bool
	IncludeConventions bool
}

// MCPServerConfig holds MCP server configuration.
type MCPServerConfig struct {
	Transport   string
	Command     string
	Args        []string
	URL         string
	Env         map[string]string
	Headers     map[string]string
	AutoConnect bool
}

// HooksSettings holds hooks configuration.
type HooksSettings struct {
	Enabled bool
	Hooks   []HookDefinition
}

// HookEvent represents hook event types.
type HookEvent string

const (
	HookEventSessionStart      HookEvent = "session-start"
	HookEventSessionEnd        HookEvent = "session-end"
	HookEventPreClear          HookEvent = "pre-clear"
	HookEventPrePrompt         HookEvent = "pre-prompt"
	HookEventPreTool           HookEvent = "pre-tool"
	HookEventPostTool          HookEvent = "post-tool"
	HookEventFileModified      HookEvent = "file-modified"
	HookEventStop              HookEvent = "stop"
	HookEventPostResponse      HookEvent = "post-response"
	HookEventSubagentStop      HookEvent = "subagent-stop"
	HookEventPermissionRequest HookEvent = "permission-request"
	HookEventNotification      HookEvent = "notification"
	HookEventSessionError      HookEvent = "session-error"

	HookEventAutomodeStart      HookEvent = "automode:start"
	HookEventAutomodeIteration  HookEvent = "automode:iteration"
	HookEventAutomodeCheckpoint HookEvent = "automode:checkpoint"
	HookEventAutomodePause      HookEvent = "automode:pause"
	HookEventAutomodeResume     HookEvent = "automode:resume"
	HookEventAutomodeCancel     HookEvent = "automode:cancel"
	HookEventAutomodeComplete   HookEvent = "automode:complete"
	HookEventAutomodeError      HookEvent = "automode:error"

	HookEventAutoresearchStart    HookEvent = "autoresearch:start"
	HookEventAutoresearchPause    HookEvent = "autoresearch:pause"
	HookEventAutoresearchInit     HookEvent = "autoresearch:init"
	HookEventAutoresearchBefore   HookEvent = "autoresearch:before"
	HookEventAutoresearchRun      HookEvent = "autoresearch:run"
	HookEventAutoresearchAfter    HookEvent = "autoresearch:after"
	HookEventAutoresearchLog      HookEvent = "autoresearch:log"
	HookEventAutoresearchDecision HookEvent = "autoresearch:decision"
	HookEventAutoresearchReplay   HookEvent = "autoresearch:replay"
	HookEventAutoresearchRescore  HookEvent = "autoresearch:rescore"
	HookEventAutoresearchPrune    HookEvent = "autoresearch:prune"
	HookEventAutoresearchComplete HookEvent = "autoresearch:complete"
	HookEventAutoresearchError    HookEvent = "autoresearch:error"

	HookEventPreLearn  HookEvent = "pre-learn"
	HookEventPostLearn HookEvent = "post-learn"

	HookEventTeamCreated     HookEvent = "team-created"
	HookEventTeammateSpawned HookEvent = "teammate-spawned"
	HookEventTeammateIdle    HookEvent = "teammate-idle"
	HookEventTaskAssigned    HookEvent = "task-assigned"
	HookEventTaskCompleted   HookEvent = "task-completed"
	HookEventTeamShutdown    HookEvent = "team-shutdown"

	HookEventReviewStart     HookEvent = "review:start"
	HookEventReviewEnd       HookEvent = "review:end"
	HookEventReviewPaused    HookEvent = "review:paused"
	HookEventReviewFailed    HookEvent = "review:failed"
	HookEventReviewCompleted HookEvent = "review:completed"

	HookEventModeChange      HookEvent = "mode-change"
	HookEventContextCompact  HookEvent = "context:compact"
	HookEventContextOverflow HookEvent = "context:overflow"
	HookEventContextWarning  HookEvent = "context:warning"
	HookEventContextCritical HookEvent = "context:critical"
)

// HookDefinition defines a lifecycle hook.
type HookDefinition struct {
	Event       HookEvent
	Command     string
	Description string
	Enabled     bool
	Timeout     int
	Async       bool
	Matcher     string
	Filter      *HookFilter
}

// HookFilter limits when a hook fires.
type HookFilter struct {
	Tool []string
	Path []string
}

// PromptParams holds prompt request parameters.
type PromptParams struct {
	Message       string            `json:"message"`
	Context       *PromptContext    `json:"context,omitempty"`
	Images        []ImageAttachment `json:"images,omitempty"`
	ThinkingLevel string            `json:"thinkingLevel,omitempty"`
	AgentsMd      interface{}       `json:"agentsMd,omitempty"`
	StopWhen      []StopCondition   `json:"-"`
}

// PromptContext holds context for a prompt.
type PromptContext struct {
	Files     []string         `json:"files,omitempty"`
	Selection *Selection       `json:"selection,omitempty"`
	AgentsMd  *AgentsMdContext `json:"agentsMd,omitempty"`
}

// Selection represents a text selection.
type Selection struct {
	File      string `json:"file"`
	StartLine int    `json:"startLine"`
	EndLine   int    `json:"endLine"`
	Text      string `json:"text"`
}

// AgentsMdContext holds AGENTS.md context for a prompt.
type AgentsMdContext struct {
	Content string `json:"content"`
	Path    string `json:"path,omitempty"`
	Auto    bool   `json:"auto,omitempty"`
}

// ImageAttachment represents an image attachment.
type ImageAttachment struct {
	Data     string `json:"data"`
	MimeType string `json:"mimeType"`
	Filename string `json:"filename,omitempty"`
}

// GetStateResult holds agent state.
type GetStateResult struct {
	Status         string
	SessionID      string
	Model          string
	Workspace      string
	ContextPercent float64
	MessageCount   int
}

// GetMessagesResult holds message history.
type GetMessagesResult struct {
	Messages []RPCMessage
}

// RPCMessage represents a conversation message.
type RPCMessage struct {
	ID        string
	Role      string
	Content   string
	Timestamp string
	ToolCalls []ToolCall
}

// ToolCall represents a tool call within a message.
type ToolCall struct {
	ID   string
	Name string
	Args map[string]interface{}
}

// ModelInfo holds model information.
type ModelInfo struct {
	ID          string
	DisplayName string
	Description string
}

// AgentInfo holds subagent information.
type AgentInfo struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	Tools            []string `json:"tools"`
	Model            string   `json:"model,omitempty"`
	Source           string   `json:"source,omitempty"`
	ExtensionID      string   `json:"extensionId,omitempty"`
	ExtensionVersion string   `json:"extensionVersion,omitempty"`
	ExtensionScope   string   `json:"extensionScope,omitempty"`
}

// UnmarshalJSON validates the required registry metadata without exposing CLI prompts.
func (a *AgentInfo) UnmarshalJSON(data []byte) error {
	type metadata AgentInfo
	var wire struct {
		metadata
		ID          *string   `json:"id"`
		Name        *string   `json:"name"`
		Description *string   `json:"description"`
		Tools       []*string `json:"tools"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	if wire.ID == nil || wire.Name == nil || wire.Description == nil || wire.Tools == nil {
		return fmt.Errorf("agent requires id, name, description, and tools")
	}
	if scope := wire.ExtensionScope; scope != "" && scope != "user" && scope != "project" {
		return fmt.Errorf("agent extensionScope must be user or project")
	}
	parsed := AgentInfo(wire.metadata)
	parsed.ID, parsed.Name, parsed.Description = *wire.ID, *wire.Name, *wire.Description
	parsed.Tools = make([]string, len(wire.Tools))
	for i, tool := range wire.Tools {
		if tool == nil {
			return fmt.Errorf("agent tools must contain strings")
		}
		parsed.Tools[i] = *tool
	}
	*a = parsed
	return nil
}

// ContextUsage holds context window breakdown.
type ContextUsage struct {
	SystemPrompt int
	Tools        int
	Messages     int
	MCPTools     int
	MemoryFiles  int
	Total        int
}

// AccountInfo holds account information.
type AccountInfo struct {
	Email            string
	Organization     string
	SubscriptionType string
}

// SessionStats holds session statistics.
type SessionStats struct {
	TotalCost     float64
	TotalTokens   int
	InputTokens   int
	OutputTokens  int
	RequestCount  int
	Duration      float64
	ToolCallCount int
	StartedAt     string
	EndedAt       string
}

// SessionMetadata holds session metadata.
type SessionMetadata struct {
	SessionID    string
	CreatedAt    string
	LastActiveAt string
	ClosedAt     string
	ProjectPath  string
	ProjectName  string
	Model        string
	MessageCount int
	Summary      string
	Status       string
	ExitCode     int
	Type         string
}

// RunResult holds the result of a run.
type RunResult struct {
	ID     string
	Status string
	Text   string
	Events []Event
	Steps  []AgentStep
}

// Event is the union of all SDK events.
type Event interface {
	eventType() string
}

// GenericEvent preserves notifications introduced by a newer CLI when the SDK
// does not yet have a dedicated event type.
type GenericEvent struct {
	Type   string          `json:"type"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func (e GenericEvent) eventType() string { return e.Type }

// AutomodeIterationEvent reports one completed auto-mode iteration.
type AutomodeIterationEvent struct {
	Type       string   `json:"type"`
	SessionID  string   `json:"sessionId"`
	Iteration  int      `json:"iteration"`
	Actions    []string `json:"actions"`
	TokensUsed *int     `json:"tokensUsed,omitempty"`
	Timestamp  string   `json:"timestamp"`
}

func (e AutomodeIterationEvent) eventType() string { return "automode_iteration" }

// AutomodeCompleteEvent reports terminal auto-mode file and iteration totals.
type AutomodeCompleteEvent struct {
	Type          string `json:"type"`
	SessionID     string `json:"sessionId"`
	Iterations    int    `json:"iterations"`
	FilesCreated  int    `json:"filesCreated"`
	FilesModified int    `json:"filesModified"`
	Timestamp     string `json:"timestamp"`
}

func (e AutomodeCompleteEvent) eventType() string { return "automode_complete" }

// AutomodeErrorEvent reports an auto-mode terminal failure.
type AutomodeErrorEvent struct {
	Type      string `json:"type"`
	SessionID string `json:"sessionId"`
	Error     string `json:"error"`
	Timestamp string `json:"timestamp"`
}

func (e AutomodeErrorEvent) eventType() string { return "automode_error" }

// HookPreToolEvent is emitted immediately before hook processing for a tool.
type HookPreToolEvent struct {
	Type      string                 `json:"type"`
	ToolID    string                 `json:"toolId"`
	ToolName  string                 `json:"toolName"`
	Args      map[string]interface{} `json:"args"`
	Timestamp string                 `json:"timestamp"`
}

func (e HookPreToolEvent) eventType() string { return "hook_pre_tool" }

// HookPostToolEvent is emitted after hook processing for a tool completes.
type HookPostToolEvent struct {
	Type      string  `json:"type"`
	ToolID    string  `json:"toolId"`
	ToolName  string  `json:"toolName"`
	Success   bool    `json:"success"`
	Duration  float64 `json:"duration"`
	Output    *string `json:"output,omitempty"`
	Timestamp string  `json:"timestamp"`
}

func (e HookPostToolEvent) eventType() string { return "hook_post_tool" }

// HookPrePromptEvent is emitted before the CLI sends a prompt to its model.
type HookPrePromptEvent struct {
	Type           string   `json:"type"`
	Instruction    string   `json:"instruction"`
	MentionedFiles []string `json:"mentionedFiles"`
	Timestamp      string   `json:"timestamp"`
}

func (e HookPrePromptEvent) eventType() string { return "hook_pre_prompt" }

// TokenAccountingStatus reports whether token counts are measured or
// unavailable for a response.
type TokenAccountingStatus string

const (
	TokenAccountingActual      TokenAccountingStatus = "actual"
	TokenAccountingUnavailable TokenAccountingStatus = "unavailable"
)

// HookPostResponseEvent is emitted after the CLI receives a model response.
type HookPostResponseEvent struct {
	Type              string                 `json:"type"`
	TokensUsed        int                    `json:"tokensUsed"`
	TokensUsageStatus *TokenAccountingStatus `json:"tokensUsageStatus,omitempty"`
	ToolCallsCount    int                    `json:"toolCallsCount"`
	Duration          float64                `json:"duration"`
	Timestamp         string                 `json:"timestamp"`
}

func (e HookPostResponseEvent) eventType() string { return "hook_post_response" }

// HookFileChangeType is the kind of file-system change reported by a hook.
type HookFileChangeType string

const (
	HookFileCreated  HookFileChangeType = "create"
	HookFileModified HookFileChangeType = "modify"
	HookFileDeleted  HookFileChangeType = "delete"
)

// HookFileModifiedEvent is emitted when a tool changes a file.
type HookFileModifiedEvent struct {
	Type       string             `json:"type"`
	FilePath   string             `json:"filePath"`
	ChangeType HookFileChangeType `json:"changeType"`
	ToolID     string             `json:"toolId"`
	Timestamp  string             `json:"timestamp"`
}

func (e HookFileModifiedEvent) eventType() string { return "file_modified" }

// HookSessionErrorEvent is emitted when agent execution fails.
type HookSessionErrorEvent struct {
	Type      string                 `json:"type"`
	Error     string                 `json:"error"`
	Code      *string                `json:"code,omitempty"`
	Context   map[string]interface{} `json:"context,omitempty"`
	Timestamp string                 `json:"timestamp"`
}

func (e HookSessionErrorEvent) eventType() string { return "hook_session_error" }

// UpdateAvailableEvent carries the autohand.updateAvailable notification.
type UpdateAvailableEvent struct {
	Type           string  `json:"type"`
	CurrentVersion string  `json:"currentVersion"`
	LatestVersion  string  `json:"latestVersion"`
	Channel        string  `json:"channel"`
	UpdateCommand  string  `json:"updateCommand"`
	ReleaseURL     *string `json:"releaseUrl,omitempty"`
}

func (e UpdateAvailableEvent) eventType() string { return "update_available" }

// SkillAttachmentEvent carries the autohand.skillAttachment notification.
type SkillAttachmentEvent struct {
	Type      string                 `json:"type"`
	Receipt   map[string]interface{} `json:"receipt"`
	Timestamp string                 `json:"timestamp"`
}

func (e SkillAttachmentEvent) eventType() string { return "skill_attachment" }

// HookProgramStatusEvent carries the autohand.hook.programStatus notification.
type HookProgramStatusEvent struct {
	Type      string  `json:"type"`
	State     string  `json:"state"`
	Timestamp string  `json:"timestamp"`
	Id        *string `json:"id,omitempty"`
	App       *string `json:"app,omitempty"`
	Title     *string `json:"title,omitempty"`
	Message   *string `json:"message,omitempty"`
	Kind      *string `json:"kind,omitempty"`
	Progress  *int    `json:"progress,omitempty"`
}

func (e HookProgramStatusEvent) eventType() string { return "hook_program_status" }

// HookStopEvent is emitted when an agent turn stops.
type HookStopEvent struct {
	Outcome           *string                `json:"outcome,omitempty"`
	Type              string                 `json:"type"`
	TokensUsed        int                    `json:"tokensUsed"`
	TokensUsageStatus *TokenAccountingStatus `json:"tokensUsageStatus,omitempty"`
	ToolCallsCount    int                    `json:"toolCallsCount"`
	Duration          float64                `json:"duration"`
	Timestamp         string                 `json:"timestamp"`
}

func (e HookStopEvent) eventType() string { return "hook_stop" }

// HookSessionStartType identifies how a session started.
type HookSessionStartType string

const (
	HookSessionStartup HookSessionStartType = "startup"
	HookSessionResume  HookSessionStartType = "resume"
	HookSessionClear   HookSessionStartType = "clear"
)

// HookSessionStartEvent is emitted when a session begins.
type HookSessionStartEvent struct {
	Type        string               `json:"type"`
	SessionType HookSessionStartType `json:"sessionType"`
	Timestamp   string               `json:"timestamp"`
}

func (e HookSessionStartEvent) eventType() string { return "hook_session_start" }

// HookSessionEndReason identifies why a session ended.
type HookSessionEndReason string

const (
	HookSessionQuit  HookSessionEndReason = "quit"
	HookSessionReset HookSessionEndReason = "clear"
	HookSessionExit  HookSessionEndReason = "exit"
	HookSessionError HookSessionEndReason = "error"
)

// HookSessionEndEvent is emitted when a session ends.
type HookSessionEndEvent struct {
	Type      string               `json:"type"`
	Reason    HookSessionEndReason `json:"reason"`
	Duration  float64              `json:"duration"`
	Timestamp string               `json:"timestamp"`
}

func (e HookSessionEndEvent) eventType() string { return "hook_session_end" }

// HookSubagentStopEvent is emitted when a subagent finishes.
type HookSubagentStopEvent struct {
	Status       *string `json:"status,omitempty"`
	Reason       *string `json:"reason,omitempty"`
	Type         string  `json:"type"`
	SubagentID   string  `json:"subagentId"`
	SubagentName string  `json:"subagentName"`
	SubagentType string  `json:"subagentType"`
	Success      bool    `json:"success"`
	Duration     float64 `json:"duration"`
	Error        *string `json:"error,omitempty"`
	Timestamp    string  `json:"timestamp"`
}

func (e HookSubagentStopEvent) eventType() string { return "hook_subagent_stop" }

// HookPermissionRequestEvent is emitted before a permission prompt is shown.
type HookPermissionRequestEvent struct {
	Type      string                 `json:"type"`
	Tool      string                 `json:"tool"`
	Path      *string                `json:"path,omitempty"`
	Command   *string                `json:"command,omitempty"`
	Args      map[string]interface{} `json:"args,omitempty"`
	Timestamp string                 `json:"timestamp"`
}

func (e HookPermissionRequestEvent) eventType() string { return "hook_permission_request" }

// HookNotificationEvent is emitted when a user-facing notice is sent.
type HookNotificationEvent struct {
	Type             string `json:"type"`
	NotificationType string `json:"notificationType"`
	Message          string `json:"message"`
	Timestamp        string `json:"timestamp"`
}

func (e HookNotificationEvent) eventType() string { return "hook_notification" }

// HookContextCompactedEvent is emitted after context compaction.
type HookContextCompactedEvent struct {
	Type         string  `json:"type"`
	CroppedCount int     `json:"croppedCount"`
	Summary      *string `json:"summary,omitempty"`
	UsagePercent float64 `json:"usagePercent"`
	Reason       string  `json:"reason"`
	Timestamp    string  `json:"timestamp"`
}

func (e HookContextCompactedEvent) eventType() string { return "hook_context_compacted" }

// HookContextOverflowEvent is emitted when context overflow is resolved.
type HookContextOverflowEvent struct {
	Type         string  `json:"type"`
	TokensBefore int     `json:"tokensBefore"`
	TokensAfter  int     `json:"tokensAfter"`
	CroppedCount int     `json:"croppedCount"`
	UsagePercent float64 `json:"usagePercent"`
	Timestamp    string  `json:"timestamp"`
}

func (e HookContextOverflowEvent) eventType() string { return "hook_context_overflow" }

// HookContextWarningEvent is emitted at the context warning threshold.
type HookContextWarningEvent struct {
	Type            string  `json:"type"`
	UsagePercent    float64 `json:"usagePercent"`
	RemainingTokens int     `json:"remainingTokens"`
	Timestamp       string  `json:"timestamp"`
}

func (e HookContextWarningEvent) eventType() string { return "hook_context_warning" }

// HookContextCriticalEvent is emitted at the context critical threshold.
type HookContextCriticalEvent struct {
	Type            string  `json:"type"`
	UsagePercent    float64 `json:"usagePercent"`
	RemainingTokens int     `json:"remainingTokens"`
	Timestamp       string  `json:"timestamp"`
}

func (e HookContextCriticalEvent) eventType() string { return "hook_context_critical" }

// MCPInvocationRequestEvent asks the SDK client to execute a VS Code MCP tool
// and answer with RespondToMCPInvocation.
type MCPInvocationRequestEvent struct {
	Type      string                 `json:"type"`
	RequestID string                 `json:"requestId"`
	ToolName  string                 `json:"toolName"`
	Args      map[string]interface{} `json:"args"`
	Timestamp string                 `json:"timestamp"`
}

func (e MCPInvocationRequestEvent) eventType() string { return "mcp_invoke_request" }

// MCPToolsChangedEvent reports the complete current set of extension-provided
// MCP tools.
type MCPToolsChangedEvent struct {
	Type      string        `json:"type"`
	Tools     []MCPToolInfo `json:"tools"`
	Timestamp string        `json:"timestamp"`
}

func (e MCPToolsChangedEvent) eventType() string { return "mcp_tools_changed" }

// LearningProgressStatus identifies the active learning workflow phase.
type LearningProgressStatus string

const (
	LearningAnalyzing       LearningProgressStatus = "analyzing"
	LearningLoadingRegistry LearningProgressStatus = "loading-registry"
	LearningEvaluating      LearningProgressStatus = "evaluating"
	LearningGenerating      LearningProgressStatus = "generating"
	LearningUpdating        LearningProgressStatus = "updating"
)

// LearningProgressEvent reports progress from recommend, update, or generate
// learning workflows.
type LearningProgressEvent struct {
	Type      string                 `json:"type"`
	Status    LearningProgressStatus `json:"status"`
	Timestamp string                 `json:"timestamp"`
}

func (e LearningProgressEvent) eventType() string { return "learn_progress" }

// AgentStartEvent is emitted when the agent starts.
type AgentStartEvent struct {
	Type      string `json:"type"`
	SessionID string `json:"sessionId"`
	Model     string `json:"model"`
	Workspace string `json:"workspace"`
	Timestamp string `json:"timestamp"`
}

func (e AgentStartEvent) eventType() string { return "agent_start" }

// AgentEndEvent is emitted when the agent ends.
type AgentEndEvent struct {
	Type      string `json:"type"`
	SessionID string `json:"sessionId"`
	Reason    string `json:"reason"`
	Timestamp string `json:"timestamp"`
}

func (e AgentEndEvent) eventType() string { return "agent_end" }

// TurnStartEvent is emitted when a turn starts.
type TurnStartEvent struct {
	Type      string `json:"type"`
	TurnID    string `json:"turnId"`
	Timestamp string `json:"timestamp"`
}

func (e TurnStartEvent) eventType() string { return "turn_start" }

// TurnEndEvent is emitted when a turn ends.
type TurnEndEvent struct {
	Reason            string  `json:"reason,omitempty"`
	Type              string  `json:"type"`
	TurnID            string  `json:"turnId"`
	Timestamp         string  `json:"timestamp"`
	TokensUsed        int     `json:"tokensUsed,omitempty"`
	TokensUsageStatus string  `json:"tokensUsageStatus,omitempty"`
	DurationMs        int     `json:"durationMs,omitempty"`
	ContextPercent    float64 `json:"contextPercent,omitempty"`
}

func (e TurnEndEvent) eventType() string { return "turn_end" }

// MessageStartEvent is emitted when message generation starts.
type MessageStartEvent struct {
	Type      string `json:"type"`
	MessageID string `json:"messageId"`
	Role      string `json:"role"`
	Timestamp string `json:"timestamp"`
}

func (e MessageStartEvent) eventType() string { return "message_start" }

// MessageUpdateEvent is emitted for streaming message deltas.
type MessageUpdateEvent struct {
	Type      string `json:"type"`
	MessageID string `json:"messageId,omitempty"`
	Delta     string `json:"delta"`
	Thought   string `json:"thought,omitempty"`
	Timestamp string `json:"timestamp"`
}

func (e MessageUpdateEvent) eventType() string { return "message_update" }

// MessageEndEvent is emitted when message generation ends.
type MessageEndEvent struct {
	Type      string `json:"type"`
	MessageID string `json:"messageId"`
	Content   string `json:"content"`
	Timestamp string `json:"timestamp"`
}

func (e MessageEndEvent) eventType() string { return "message_end" }

// ToolStartEvent is emitted when a tool starts executing.
type ToolStartEvent struct {
	ParentToolID *string                `json:"parentToolId,omitempty"`
	Type         string                 `json:"type"`
	ToolID       string                 `json:"toolId"`
	ToolName     string                 `json:"toolName"`
	Args         map[string]interface{} `json:"args"`
	Timestamp    string                 `json:"timestamp"`
}

func (e ToolStartEvent) eventType() string { return "tool_start" }

// ToolUpdateEvent is emitted for streaming tool output.
type ToolUpdateEvent struct {
	Type      string `json:"type"`
	ToolID    string `json:"toolId"`
	Output    string `json:"output"`
	Stream    string `json:"stream"`
	Timestamp string `json:"timestamp"`
}

func (e ToolUpdateEvent) eventType() string { return "tool_update" }

// ToolEndEvent is emitted when a tool finishes.
type ToolEndEvent struct {
	ParentToolID *string `json:"parentToolId,omitempty"`
	Interrupted  *bool   `json:"interrupted,omitempty"`
	Type         string  `json:"type"`
	ToolID       string  `json:"toolId"`
	ToolName     string  `json:"toolName"`
	Success      bool    `json:"success"`
	Output       string  `json:"output,omitempty"`
	Error        string  `json:"error,omitempty"`
	Timestamp    string  `json:"timestamp"`
}

func (e ToolEndEvent) eventType() string { return "tool_end" }

// FileModifiedEvent is retained as a compatibility alias.
type FileModifiedEvent = HookFileModifiedEvent

// PermissionRequestEvent is emitted when the agent requests permission.
type PermissionRequestEvent struct {
	Type        string            `json:"type"`
	RequestID   string            `json:"requestId"`
	Tool        string            `json:"tool"`
	Description string            `json:"description"`
	Context     PermissionContext `json:"context"`
	Options     []string          `json:"options,omitempty"`
	Timestamp   string            `json:"timestamp"`
}

func (e PermissionRequestEvent) eventType() string { return "permission_request" }

// PermissionContext holds permission request context.
type PermissionContext struct {
	Command string   `json:"command,omitempty"`
	Path    string   `json:"path,omitempty"`
	Args    []string `json:"args,omitempty"`
}

// ErrorEvent is emitted on errors.
type ErrorEvent struct {
	Err         error  `json:"-"`
	Type        string `json:"type"`
	Code        int    `json:"code"`
	Message     string `json:"message"`
	Recoverable bool   `json:"recoverable"`
	Timestamp   string `json:"timestamp"`
}

func (e ErrorEvent) eventType() string { return "error" }

// DetectProviderFromModel infers the provider from a model identifier.
func DetectProviderFromModel(model string) ProviderName {
	if model == "" {
		return ProviderOpenRouter
	}
	m := strings.ToLower(model)
	if m == "fantail" || m == "moa" || strings.HasPrefix(m, "autohandai/") {
		return ProviderAutohandAI
	}
	if strings.Contains(m, "glm") || strings.Contains(m, "z-ai") {
		return ProviderZai
	}
	if strings.Contains(m, "/") && !strings.Contains(m, "gpt") && !strings.Contains(m, "claude") {
		return ProviderOpenRouter
	}
	if strings.Contains(m, "gpt") || strings.Contains(m, "o1") || strings.Contains(m, "chatgpt") {
		return ProviderOpenAI
	}
	if strings.Contains(m, "claude") {
		return ProviderOpenRouter
	}
	if strings.Contains(m, "azure") || strings.HasPrefix(m, "gpt-4") || strings.HasPrefix(m, "gpt-5") {
		return ProviderAzure
	}
	if strings.Contains(m, "grok") {
		return ProviderXai
	}
	if strings.Contains(m, "deepseek") {
		return ProviderDeepSeek
	}
	if strings.Contains(m, "gemini") || strings.Contains(m, "vertex") {
		return ProviderVertexAI
	}
	if strings.Contains(m, "nvidia") {
		return ProviderNvidia
	}
	if strings.Contains(m, "cerebras") {
		return ProviderCerebras
	}
	if strings.Contains(m, "llama") || strings.Contains(m, "mistral") || strings.Contains(m, "codellama") {
		return ProviderOllama
	}
	return ProviderOpenRouter
}

// allowDecision maps a scope to an allow decision.
func allowDecision(scope DecisionScope) PermissionDecision {
	switch scope {
	case ScopeOnce:
		return DecisionAllowOnce
	case ScopeSession:
		return DecisionAllowSession
	case ScopeProject:
		return DecisionAllowAlwaysProject
	case ScopeUser:
		return DecisionAllowAlwaysUser
	default:
		return DecisionAllowOnce
	}
}

// denyDecision maps a scope to a deny decision.
func denyDecision(scope DecisionScope) PermissionDecision {
	switch scope {
	case ScopeOnce:
		return DecisionDenyOnce
	case ScopeSession:
		return DecisionDenySession
	case ScopeProject:
		return DecisionDenyAlwaysProject
	case ScopeUser:
		return DecisionDenyAlwaysUser
	default:
		return DecisionDenyOnce
	}
}

// IsSkillFilePath returns true if ref looks like a file path to a skill.
func IsSkillFilePath(ref string) bool {
	return strings.HasSuffix(ref, ".md") || strings.Contains(ref, "/") || strings.Contains(ref, "\\")
}

// GetSkillName extracts the skill name from a reference.
func GetSkillName(ref SkillRef) string {
	if ref.Name != "" {
		return ref.Name
	}
	if ref.Path != "" {
		base := filepath.Base(ref.Path)
		parts := strings.Split(base, ".")
		if len(parts) > 0 {
			return parts[0]
		}
	}
	return ""
}

// GetSkillPath extracts the file path from a reference if applicable.
func GetSkillPath(ref SkillRef) string {
	if ref.Path != "" {
		return ref.Path
	}
	return ""
}

// AgentOptions extends Config with high-level agent conveniences.
type AgentOptions struct {
	Config
	Instructions string
}

// JsonParseOptions configures optional JSON validation.
type JsonParseOptions[T any] struct {
	Validate func(interface{}) (T, error)
}

// JsonRunOptions configures JSON-mode runs.
type JsonRunOptions[T any] struct {
	SchemaName         string
	Schema             interface{}
	OutputInstructions string
	JsonParseOptions[T]
}
