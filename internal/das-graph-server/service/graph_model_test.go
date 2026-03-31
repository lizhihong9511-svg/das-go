package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/options"
	"testing"
)

func TestGraphModelService_GenModel(t *testing.T) {

	graphIds := []string{"1988045248775933953", "1234567890xxxx"}
	filepath := "D:\\workspace\\pw-go\\das-go\\10kV桃71桃隧线单线图_1_2026-03-03_04-22-43.xml"
	graphdatabase.InitGraphDatabase(options.NewFalkorDBOptions())
	for _, graphId := range graphIds {
		newGraphModelService(graphdatabase.GetGraphDB()).genModel(context.Background(), graphId, filepath)
	}
}
func TestGraphModelService_CleanModel(t *testing.T) {
	graphId := "1988045248775933953"
	//filepath := "D:\\workspace\\pw-go\\das-go\\10kV桃71桃隧线单线图_1_2026-03-03_04-22-43.xml"
	graphdatabase.InitGraphDatabase(options.NewFalkorDBOptions())
	err := newGraphModelService(graphdatabase.GetGraphDB()).cleanModel(context.Background(), graphId)
	fmt.Println(err)
}
