package cron

import (
	"McpServer/dao/model/ws_model"
	"McpServer/global"
	"McpServer/service"
	"context"
	"database/sql"
	"fmt"
	"gorm.io/gorm"
	"log"
	"time"
)

type DealPendingMessage struct {
}

func init() {
	register("dealPendingMessage", "1 * * * * *", &DealPendingMessage{})
}
func (D *DealPendingMessage) handleSchedulerWork() {
	ctx := context.Background()
	db := global.DB
	nowTime := time.Now()
	fmt.Println("----开始处理数据-------")
	// 查询待发送的消息
	rows, err := db.Model(&ws_model.MessageEntity{}).Where("is_send = 0 AND notify_time <= ?", nowTime).Rows()
	if err != nil {
		log.Printf("查询待发送消息失败: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		handleSingleMessage(ctx, db, rows)
	}
}

func handleSingleMessage(ctx context.Context, db *gorm.DB, rows *sql.Rows) {
	var messageInfo ws_model.MessageEntity
	tx := global.DB.WithContext(ctx)

	// ScanRows 方法用于将一行记录扫描至结构体
	err := db.ScanRows(rows, &messageInfo)
	if err != nil {
		log.Printf("扫描消息记录失败: %v", err)
		return
	}

	var messageId = messageInfo.MessageID
	fmt.Printf("messageId:%v", messageId)

	// 更新消息的发送状态
	if err = tx.Model(&ws_model.MessageEntity{}).Where("message_id = ?", messageId).Update("is_send", 1).Error; err != nil {
		log.Printf("更新消息发送状态失败, messageId: %s, 错误: %v", messageId, err)
		return
	}

	// 启动子协程来处理 handleSendMessage
	go func(messageId string) {
		err := service.HandleSendMessage(ctx, messageId)
		if err != nil {
			log.Printf("handleSendMessage: 发送消息失败, messageId: %s, 错误: %v", messageId, err)
		} else {
			log.Printf("handleSendMessage: 发送消息成功, messageId: %s", messageId)
		}
	}(messageId)
	fmt.Printf("messageId:%v,处理完毕！", messageId)
}
