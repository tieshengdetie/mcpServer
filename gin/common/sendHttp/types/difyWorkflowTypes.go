package types

type WorkflowResponse struct {
	Data          WorkflowData `json:"data"`
	TaskID        string       `json:"task_id"`
	WorkflowRunID string       `json:"workflow_run_id"`
}
type WorkflowData struct {
	CreatedAt   int         `json:"created_at"`
	ElapsedTime float64     `json:"elapsed_time"`
	Error       interface{} `json:"error"`
	FinishedAt  int         `json:"finished_at"`
	ID          string      `json:"id"`
	Outputs     Outputs     `json:"outputs"`
	Status      string      `json:"status"`
	TotalSteps  int         `json:"total_steps"`
	TotalTokens int         `json:"total_tokens"`
	WorkflowID  string      `json:"workflow_id"`
}
type Outputs struct {
	Text string `json:"text"`
}
type AiScoreResponse struct {
	TotalScore    float64               `json:"total_score"`    // 所有题目的总分
	QuestionCount int64                 `json:"question_count"` // 题目数量
	QuestionInfo  []AiScoreQuestionInfo `json:"question_info"`  // 题目信息
}

type AiScoreQuestionInfo struct {
	QuestionID int64               `json:"question_id"` // 题目ID
	Score      float64             `json:"score"`       // 题目得分
	Children   []AiScoreChildScore `json:"children"`    // 子题目的得分信息
}

type AiScoreChildScore struct {
	QuestionID int64   `json:"question_id"` // 题目ID
	Score      float64 `json:"score"`       // 题目得分（注意：这里是字符串类型）
}

type AiScoreQuestion struct {
	QuestionId      int64                  `json:"question_id"`      // 题目ID
	QuestionType    string                 `json:"question_type"`    // 题目类型
	DifficultFactor float64                `json:"difficult_factor"` // 题目难度系数
	ImportantFactor float64                `json:"important_factor"` // 题目的权重系数
	Content         string                 `json:"content"`          // 题目的具体内容
	Options         []string               `json:"options"`          //题目的选项
	Children        []AiScoreChildQuestion `json:"children"`         // 子题目
}

type AiScoreChildQuestion struct {
	QuestionId   int64    `json:"question_id"`   // 题目ID
	Content      string   `json:"content"`       // 题目的具体内容
	QuestionType string   `json:"question_type"` // 题目类型
	Options      []string `json:"options"`
}

type AiScoreQuestionV2 struct {
	QuestionId   int64                  `json:"question_id"`   // 题目ID
	QuestionType string                 `json:"question_type"` // 题目类型
	Content      string                 `json:"content"`       // 题目的具体内容
	Options      []string               `json:"options"`       //题目的选项
	Children     []AiScoreChildQuestion `json:"children"`      // 子题目
}

// ChildQuestion 表示子题的结构体
type ChildQuestion struct {
	QuestionID   int64  `json:"question_id"`   // 小题题目ID
	QuestionCat  int64  `json:"question_cat"`  // 小题题目分类
	QuestionType string `json:"question_type"` // 小题题目类型
}

// ParentQuestion 表示大题的结构体

type AiScoreV2ParentQuestion struct {
	QuestionID   int64           `json:"question_id"`   // 大题题目ID
	QuestionType string          `json:"question_type"` // 大题题目类型
	QuestionCat  int64           `json:"question_cat"`  // 大题题目分类
	Children     []ChildQuestion `json:"children"`      // 子题数组
}

type AIMakeWordResponse struct {
	Words []Words `json:"words"`
}

type Words struct {
	Word    string `json:"word"`
	Meaning string `json:"meaning"`
}
