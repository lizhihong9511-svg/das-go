package database

//
//import (
//	"fmt"
//	"git.utapp.cn/das-go/internal/das-config-server/api/basicAlarm"
//	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
//
//	//"git.utapp.cn/das-go/internal/das-config-server/api/alarm"
//	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_basic_alarm"
//	"git.utapp.cn/das-go/internal/das-config-server/store"
//	"github.com/gin-gonic/gin"
//	"gorm.io/gorm"
//)
//
//type basicAlarmRepository struct {
//	db *gorm.DB
//}
//
//func (b *basicAlarmRepository) Add(c *gin.Context, t *t_basic_alarm.TBasicAlarm) (bool, error) {
//	result := b.db.WithContext(c).Create(t)
//	if result.Error != nil {
//		return false, result.Error
//	}
//	return true, nil
//}
//
//func (b *basicAlarmRepository) Update(c *gin.Context, t *t_basic_alarm.TBasicAlarm) (bool, error) {
//	result := b.db.WithContext(c).Save(t)
//	if result.Error != nil {
//		return false, result.Error
//	}
//	return true, nil
//}
//
//func (b *basicAlarmRepository) Delete(c *gin.Context, mrid string) (bool, error) {
//	//TODO implement me
//	panic("implement me")
//}
//
//func (b *basicAlarmRepository) BatchDelete(c *gin.Context, mrids []string) (bool, error) {
//	//TODO implement me
//	panic("implement me")
//}
//
//func (b *basicAlarmRepository) List(c *gin.Context, name string, aliasName string) ([]*t_basic_alarm.TBasicAlarm, error) {
//	//TODO implement me
//	panic("implement me")
//}
//
//func (b *basicAlarmRepository) Page(c *gin.Context, req basicAlarm.BasicAlarmReqPage) ([]*t_basic_alarm.TBasicAlarm, int64, error) {
//	//TODO implement me
//	var total int64
//	query := b.db.WithContext(c).Model(&t_basic_alarm.TBasicAlarm{})
//	if req.FeederMrid != nil && *req.FeederMrid != "" {
//		query.Where("feeder_mrid = ?", req.FeederMrid)
//	}
//	if req.StationMrid != nil && *req.StationMrid != "" {
//		query.Where("station_mrid = ?", req.StationMrid)
//	}
//	if req.RadioAreaMrid != nil && *req.RadioAreaMrid != "" {
//		query.Where("radio_area_mrid = ?", req.RadioAreaMrid)
//	}
//	if req.SubregionMrid != nil && *req.SubregionMrid != "" {
//		query.Where("subregion_mrid = ?", req.SubregionMrid)
//	}
//	if req.OperationType != nil {
//		query = query.Where("operation_type = ?", req.OperationType)
//	}
//	if req.AlarmState != nil {
//		query = query.Where("alarm_state = ?", req.AlarmState)
//	}
//	if req.Keyword != nil && *req.Keyword != "" {
//		keyword := "%" + *req.Keyword + "%"
//		query = query.Where("equipment_name LIKE ?", keyword)
//	}
//
//	//query = query.Where("order by alarm_time desc")
//
//	if err := query.Count(&total).Error; err != nil {
//		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
//	}
//	//查询数据
//	var records []*t_basic_alarm.TBasicAlarm
//	pageConf := gormutil.GetLimitAndOffset(req.Page, req.Rows)
//	if err := query.
//		Limit(pageConf.Limit).
//		Offset(pageConf.Offset).
//		Order("alarm_time desc").
//		Find(&records).Error; err != nil {
//		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
//	}
//	return records, total, nil
//}
//
//func NewBasicAlarmRepository(ds *datastore) store.BasicAlarmRepository {
//	return &basicAlarmRepository{
//		db: ds.db,
//	}
//}
