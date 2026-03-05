package event

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"runtime"

	"github.com/zeromicro/go-zero/core/threading"

	"github.com/AnOrigami/xy-easy-workflow/workflow/database"
	. "github.com/AnOrigami/xy-easy-workflow/workflow/engine"
	. "github.com/AnOrigami/xy-easy-workflow/workflow/model"
	"github.com/AnOrigami/xy-easy-workflow/workflow/utils/httpm"
)

const (
	crmCommentToUserUrl = "http://39.106.102.18:9821/message/send?access_token=2df7110150cdcc096c52b90ce54e83be"
)

// 这里创建了一个角色-用户的人员库，用来模拟数据库中存储的角色-用户对应关系
var RoleUser = make(map[string][]string)

func init() {
	// 初始化人事数据
	RoleUser["主管"] = []string{"张经理"}
	RoleUser["人事经理"] = []string{"人事老刘"}
	RoleUser["老板"] = []string{"李老板", "老板娘"}
	RoleUser["副总"] = []string{"赵总", "钱总", "孙总"}
}

// 示例事件
type MyEvent struct{}

// 节点结束事件
func (e *MyEvent) MyEvent_End(ProcessInstanceID int, CurrentNode *Node, PrevNode Node) error {
	// 可以做一些处理，比如通知流程开始人，节点到了哪个步骤
	processName, err := GetProcessNameByInstanceID(ProcessInstanceID)
	if err != nil {
		return err
	}
	log.Printf("--------流程[%s]节点[%s]结束-------", processName, CurrentNode.NodeName)
	return nil
}

// 通知
func (e *MyEvent) MyEvent_Notify(ProcessInstanceID int, CurrentNode *Node, PrevNode Node) error {
	processName, err := GetProcessNameByInstanceID(ProcessInstanceID)
	if err != nil {
		return err
	}
	log.Printf("--------流程[%s]节点[%s]，通知节点中对应人员--------", processName, CurrentNode.NodeName)
	if CurrentNode.NodeType == EndNode {
		log.Printf("============================== 流程[%s]结束 ==============================", processName)
		variables, err := ResolveVariables(ProcessInstanceID, []string{"$starter"})
		if err != nil {
			return err
		}
		log.Printf("通知流程创建人%s,流程[%s]已完成", variables["$starter"], processName)

	} else {
		for _, user := range CurrentNode.UserIDs {
			log.Printf("通知用户[%s],抓紧去处理", user)
		}
	}
	return nil
}

// 解析角色
func (e *MyEvent) MyEvent_ResolveRoles(ProcessInstanceID int, CurrentNode *Node, PrevNode Node) error {
	processName, err := GetProcessNameByInstanceID(ProcessInstanceID)
	if err != nil {
		return err
	}
	log.Printf("--------流程[%s]节点[%s],开始解析角色--------", processName, CurrentNode.NodeName)
	// 把用户库中对应角色的用户全部放到CurrentNode.UserIDs中去
	for _, role := range CurrentNode.Roles {
		if users, ok := RoleUser[role]; ok {
			CurrentNode.UserIDs = append(CurrentNode.UserIDs, users...)
		}
	}
	return nil
}

// 任务事件
// 在示例流程中，"副总审批"是一个会签节点，需要3个副总全部通过，节点才算通过
// 现在通过任务事件改变会签通过人数，设为只要2人通过，即算通过
func (e *MyEvent) MyEvent_TaskForceNodePass(TaskID int, CurrentNode *Node, PrevNode Node) error {
	taskInfo, err := GetTaskInfo(TaskID)
	if err != nil {
		return err
	}

	processName, err := GetProcessNameByInstanceID(taskInfo.ProcInstID)
	if err != nil {
		return err
	}
	log.Printf("--------流程[%s]节点[%s],开始任务ID[%d]结束事件--------", processName, CurrentNode.NodeName, taskInfo.TaskID)
	_, PassNum, _, err := TaskNodeStatus(taskInfo.TaskID)
	if err != nil {
		return err
	}
	// 如果通过数>=2，则:
	// 1、直接把节点中所有任务都置为通过and结束，这样节点就强制被完成
	// 2、自动生成comment，以免其他被代表的用户疑惑

	if PassNum >= 2 {
		tx := DB.Begin()

		// 找到本节点那些还没有通过的task
		var tasks []database.ProcTask
		result := tx.Where("proc_inst_id=? AND node_id=? AND batch_code=? AND is_finished=0",
			taskInfo.ProcInstID, taskInfo.NodeID, taskInfo.BatchCode).Find(&tasks)
		if result.Error != nil {
			return result.Error
		}

		// 代表他们通过
		result = tx.Model(&database.ProcTask{}).
			Where("proc_inst_id=? AND node_id=? AND batch_code=? AND is_finished=0", taskInfo.ProcInstID, taskInfo.NodeID, taskInfo.BatchCode).
			Updates(database.ProcTask{Comment: "通过人数已满2人，系统自动代表你通过", IsFinished: 1, Status: 1})
		if result.Error != nil {
			return result.Error
		}
		tx.Commit()
	}

	return nil
}

func (e *MyEvent) MyEvent_Revoke(ProcessInstanceID int, RevokeUserID string) error {
	processName, err := GetProcessNameByInstanceID(ProcessInstanceID)
	if err != nil {
		return err
	}
	log.Printf("--------流程[%s],由[%s]发起撤销--------", processName, RevokeUserID)

	return nil
}

// 解析部门管理员
func (e *MyEvent) MyEvent_ResolveAdmin(ProcessInstanceID int, CurrentNode *Node, PrevNode Node, other ...string) error {
	processName, err := GetProcessNameByInstanceID(ProcessInstanceID)
	if err != nil {
		return err
	}
	log.Printf("--------流程[%s]节点[%s],开始解析角色--------", processName, CurrentNode.NodeName)

	var kv []Variable
	if len(other) == 0 {
		return errors.New("无发起者，无法根据发起者查询对应部门负责人")
	}
	err = json.Unmarshal([]byte(other[0]), &kv)
	if err != nil {
		return err
	}
	if len(kv) == 0 {
		return errors.New("无发起者，无法根据发起者查询对应部门负责人")
	}
	// 查询当前用户所属部门
	var userids []int64
	err = CrmDB.Debug().Raw(fmt.Sprintf(`
select distinct sys_user_id
from org_user
where is_admin = true
  and organization_id in
      (select organization_id
       from org_user
       where sys_user_id = %s
       limit 1)
`, kv[0].Value)).Find(&userids).Error
	if err != nil {
		return err
	}
	msgPush(userids)
	if len(userids) > 0 {
		CurrentNode.UserIDs = []string{}
	} else {
		return errors.New("无部门管理员")
	}
	for _, uid := range userids {
		CurrentNode.UserIDs = append(CurrentNode.UserIDs, fmt.Sprintf("%d", uid))
	}
	return nil
}

// msgPush 发送消息
func msgPush(userIDs []int64) {
	if userIDs == nil || len(userIDs) == 0 || runtime.GOOS != "linux" {
		return
	}
	threading.GoSafe(func() {
		var nickName []string
		err := CrmDB.Raw("select nick_name from sys_users where deleted_at isnull and enable = 1 and id in ?", userIDs).Find(&nickName).Error
		if err != nil {
			log.Println("获取用户昵称失败", err.Error())
			return
		}
		msgPushReq := MsgPushRequest{
			MsgCategory: "crm",
			MsgPriority: "info",
			MsgTitle:    "CRM消息",
			MsgContent:  "您的crm系统中有一条待办的审批，请登录系统 [https://cm.bjxunyin.net](https://cm.bjxunyin.net) 及时处理",
			NickName:    nickName,
		}
		_, err = httpm.Do(context.Background(), http.MethodPost, crmCommentToUserUrl, msgPushReq, httpm.WithTmpLogDetail(true))
		if err != nil {
			log.Println("发送消息失败", err.Error())
		}
	})
}
