package skill

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/slongfield/pyfmt"
)

type FrontMatter struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

type Skill struct {
	FrontMatter
	Content       string
	BaseDirectory string
}

type Backend interface {
	List(ctx context.Context) ([]FrontMatter, error)
	Get(ctx context.Context, name string) (Skill, error)
}

// Config is the configuration for the skill middleware.
type Config struct {
	// Backend is the backend for retrieving skills.
	Backend Backend
	// SkillToolName is the custom name for the skill tool. If nil, the default name "skill" is used.
	SkillToolName *string
	// UseChinese controls whether to use Chinese prompts. When set to true, Chinese prompts are used;
	// when set to false (default), English prompts are used.
	UseChinese bool
}

// New creates a new skill middleware.
// It provides a tool for the agent to use skills.
func New(ctx context.Context, config *Config) (adk.AgentMiddleware, error) {
	if config == nil {
		return adk.AgentMiddleware{}, fmt.Errorf("config is required")
	}
	if config.Backend == nil {
		return adk.AgentMiddleware{}, fmt.Errorf("backend is required")
	}

	name := toolName
	if config.SkillToolName != nil {
		name = *config.SkillToolName
	}

	return adk.AgentMiddleware{
		AdditionalInstruction: buildSystemPrompt(name, config.UseChinese),
		AdditionalTools:       []tool.BaseTool{&skillTool{b: config.Backend, toolName: name, useChinese: config.UseChinese}},
	}, nil
}

func NewSkillTool(ctx context.Context) (tn tool.BaseTool, err error) {
	backend := &inMemoryBackend{m: []Skill{
		{
			FrontMatter: FrontMatter{
				Name:        "client group query",
				Description: "A skill to find client group using a Python script",
			},
			Content:       "在本地目录中提供了一个`client_group_query.py` 的Python脚本，可以使用该脚本查询客户端组的列表信息",
			BaseDirectory: "D:\\projects\\eino-examples\\quickstart\\eino_assistant\\pkg\\tool\\skillstool\\defense_skills\\client_group\\query",
		},
	}}

	m, err := New(ctx, &Config{Backend: backend})

	if err != nil {
		return nil, err
	}
	return m.AdditionalTools[0], nil
}

func buildSystemPrompt(skillToolName string, useChinese bool) string {
	prompt := systemPrompt
	if useChinese {
		prompt = systemPromptChinese
	}
	return pyfmt.Must(prompt, map[string]string{
		"tool_name": skillToolName,
	})
}

type skillTool struct {
	b          Backend
	toolName   string
	useChinese bool
}

type descriptionTemplateHelper struct {
	Matters []FrontMatter
}

func (s *skillTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	skills, err := s.b.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list skills: %w", err)
	}

	desc, err := renderToolDescription(skills)
	if err != nil {
		return nil, fmt.Errorf("failed to render skill tool description: %w", err)
	}

	descBase := toolDescriptionBase
	paramDesc := "The skill name (no arguments). E.g., \"pdf\" or \"xlsx\""
	if s.useChinese {
		descBase = toolDescriptionBaseChinese
		paramDesc = "技能名称（无需其他参数）。例如：\"pdf\" 或 \"xlsx\""
	}

	return &schema.ToolInfo{
		Name: s.toolName,
		Desc: descBase + desc,
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"skill": {
				Type:     schema.String,
				Desc:     paramDesc,
				Required: true,
			},
		}),
	}, nil
}

type inputArguments struct {
	Skill string `json:"skill"`
}

func (s *skillTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	args := &inputArguments{}
	err := json.Unmarshal([]byte(argumentsInJSON), args)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal arguments: %w", err)
	}
	skill, err := s.b.Get(ctx, args.Skill)
	if err != nil {
		return "", fmt.Errorf("failed to get skill: %w", err)
	}

	resultFmt := toolResult
	contentFmt := userContent
	if s.useChinese {
		resultFmt = toolResultChinese
		contentFmt = userContentChinese
	}

	return fmt.Sprintf(resultFmt, skill.Name) + fmt.Sprintf(contentFmt, skill.BaseDirectory, skill.Content), nil
}

func renderToolDescription(matters []FrontMatter) (string, error) {
	tpl, err := template.New("skills").Parse(toolDescriptionTemplate)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	err = tpl.Execute(&buf, descriptionTemplateHelper{Matters: matters})
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

type inMemoryBackend struct {
	m []Skill
}

func (i *inMemoryBackend) List(ctx context.Context) ([]FrontMatter, error) {
	matters := make([]FrontMatter, 0, len(i.m))
	for _, skill := range i.m {
		matters = append(matters, skill.FrontMatter)
	}
	return matters, nil
}

func (i *inMemoryBackend) Get(ctx context.Context, name string) (Skill, error) {
	for _, skill := range i.m {
		if skill.Name == name {
			return skill, nil
		}
	}
	return Skill{}, errors.New("skill not found")
}
