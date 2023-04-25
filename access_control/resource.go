package access_control

//go:generate go get golang.org/x/tools/cmd/stringer
//go:generate $GOPATH/bin/stringer -type=ResourceType
//go:generate go mod tidy
type ResourceType int32

const (
	BusinessDomain               ResourceType = iota + 1 //业务域
	BusinessModel                                        //主干业务
	BusinessForm                                         //业务表
	BusinessFlowchart                                    //流程图
	BusinessIndicator                                    //指标
	UnpublishedBusinessModel                             //任务下主干业务
	UnpublishedBusinessForm                              //任务下业务表
	UnpublishedBusinessFlowchart                         //任务下流程图
	UnpublishedBusinessIndicator                         //任务下指标
	Project                                              //项目
	Task                                                 //任务
	OperationLog                                         //操作日志
	Flowchart                                            //流水线
	Role                                                 //角色
	BusinessStructure                                    //业务架构

	BusinessStandard             //业务标准
	BusinessKnowledgeNetwork     //业务知识网络
	DataAcquisition              //数据采集
	DataConnection               //数据连接
	Metadata                     //元数据管理
	DataSecurity                 //数据安全
	DataQuality                  //数据质量
	DataProcessing               //数据加工
	DataUnderstand               //数据理解
	ILen                     int = iota
)

type Resource struct {
	BusinessDomain               int32 `type:"1"`  //业务域
	BusinessModel                int32 `type:"2"`  //主干业务
	BusinessForm                 int32 `type:"3"`  //业务表
	BusinessFlowchart            int32 `type:"4"`  //流程图
	BusinessIndicator            int32 `type:"5"`  //指标
	UnpublishedBusinessModel     int32 `type:"6"`  //任务下主干业务
	UnpublishedBusinessForm      int32 `type:"7"`  //任务下业务表
	UnpublishedBusinessFlowchart int32 `type:"8"`  //任务下流程图
	UnpublishedBusinessIndicator int32 `type:"9"`  //任务下指标
	Project                      int32 `type:"10"` //项目
	Task                         int32 `type:"11"` //任务
	OperationLog                 int32 `type:"12"` //操作日志
	Flowchart                    int32 `type:"13"` //流水线
	Role                         int32 `type:"14"` //角色
	BusinessStructure            int32 `type:"15"` //业务架构

	BusinessStandard         int32 `type:"16"` //业务标准
	BusinessKnowledgeNetwork int32 `type:"17"` //业务知识网络
	DataAcquisition          int32 `type:"18"` //数据采集
	DataConnection           int32 `type:"19"` //数据连接
	Metadata                 int32 `type:"20"` //元数据管理
	DataSecurity             int32 `type:"21"` //数据安全
	DataQuality              int32 `type:"22"` //数据质量
	DataProcessing           int32 `type:"23"` //数据加工
	DataUnderstand           int32 `type:"24"` //数据理解
}
