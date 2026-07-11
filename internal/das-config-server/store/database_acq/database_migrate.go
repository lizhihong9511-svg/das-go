package database_acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqcch"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqdd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqfw"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqnode"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsyscfg"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtopic"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitchannel"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitdd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitrtu"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityx"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyx"
	"gorm.io/gorm"
)

func migrateDatabase(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&tacqcch.TacqCch{},
		&tacqdd.TacqDd{},
		&tacqfw.TacqFw{},
		&tacqdd.TacqDd{},
		&tacqnode.TacqNode{},
		&tacqprotocol.TacqProtocol{},
		&tacqrtu.TacqRtu{},
		&tacqset.TacqSet{},
		&tacqsyscfg.TAcqSyscfg{},
		&tacqsystable.TSysTable{},
		&tacqtopic.TacqTopic{},
		&tacqyc.TacqYc{},
		&tacqyk.TacqYk{},
		&tacqyx.TacqYx{},
		&tacqtransmitrtu.TAcqTransmitRtu{},
		&tacqtransmitchannel.TTransmitCch{},
		&tacqtransmitprotocol.TTransmitProtocol{},
		&tacqtransmityx.TAcqTransmitYx{},
		&tacqtransmityc.TAcqTransmitYc{},
		&tacqtransmityk.TAcqTransmitYk{},
		&tacqtransmitset.TAcqTransmitSet{},
		&tacqtransmitdd.TAcqTransmitDd{},
	); err != nil {
		return err
	}
	return nil
}
