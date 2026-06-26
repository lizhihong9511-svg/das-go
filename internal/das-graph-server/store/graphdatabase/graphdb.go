package graphdatabase

import (
	"context"
	"git.utapp.cn/das-go/internal/pkg/options"
	"github.com/FalkorDB/falkordb-go/v2"
	"log"
)

const REAL_TIME_GRAPH = "REAL_TIME_GRAPH_TEST"

//const REAL_TIME_GRAPH = "BLACK_GRAPH"

var graphDB *falkordb.FalkorDB

// InitGraphDatabase 初始化 FalkorDB 连接
func InitGraphDatabase(opt *options.FalkordbOptions) error {
	db, err := falkordb.FalkorDBNew(&falkordb.ConnectionOption{
		Addr:     opt.Addr,
		Username: opt.Username,
		Password: opt.Password,
	})
	if err != nil {
		return err
	}
	graphDB = db
	if err = createGraphIndex(REAL_TIME_GRAPH); err != nil {
		return err
	}
	return nil
}

// GetGraphDB 获取 FalkorDB 实例
func GetGraphDB() *falkordb.FalkorDB {
	return graphDB
}

// createGraphIndex 创建图索引
func createGraphIndex(graphName string) error {
	graph := graphDB.SelectGraph(graphName)

	// 检查索引
	hasFileIndex := false
	hasGraphNodeIndex := false

	result, err := graph.Query("CALL db.indexes()", nil, nil)
	if err != nil {
		return err
	}

	for result.Next() {
		record := result.Record()
		label, ok := record.Get("label")
		if !ok {
			continue
		}
		labelStr, ok := label.(string)
		if !ok {
			continue
		}

		if labelStr == "FILE" {
			hasFileIndex = true
		} else if labelStr == "GRAPH_NODE" {
			hasGraphNodeIndex = true
		}
	}
	// TODO 索引不生效
	// 创建 FILE.id 索引
	if !hasFileIndex {
		log.Printf("为图 %s 创建 FILE.id 索引", graphName)
		_, err := graph.Query("CREATE INDEX FOR (n:FILE) ON (n.id)", nil, nil)
		if err != nil {
			return err
		}
		err = graphDB.Conn.Do(context.Background(), "GRAPH.CONSTRAINT", "CREATE", REAL_TIME_GRAPH, "UNIQUE", "NODE", "FILE", "PROPERTIES", "1", "id").Err()
		if err != nil {
			return err
		}
	}

	// 创建 GRAPH_NODE.id 索引和唯一约束
	if !hasGraphNodeIndex {
		log.Printf("为图 %s 创建 GRAPH_NODE.id 索引", graphName)
		// 这里的id1索引是因为创建关系的时候，使用UNWIND去查询节点,[{id:"n1",id1:"n2"}]
		// 必须所有的字段都具有索引，数据库才会走的索引查询
		_, err := graph.Query("CREATE INDEX FOR (n:GRAPH_NODE) ON (n.id, n.id1)", nil, nil)
		if err != nil {
			return err
		}

		// 创建唯一约束

		err = graphDB.Conn.Do(context.Background(), "GRAPH.CONSTRAINT", "CREATE", REAL_TIME_GRAPH, "UNIQUE", "NODE", "GRAPH_NODE", "PROPERTIES", "1", "id").Err()
		if err != nil {
			return err
		}
	}

	return nil
}
