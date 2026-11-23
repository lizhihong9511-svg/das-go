package constant

const (

	/*============微网协调控制器遥信点===============*/

	BlackStartSuccess       = "BlackStart_SuccessSt"      //黑启动成功告知主站黑启动成功
	BlackStartFailedNoReady = "BlackStart_NoReady"        //黑启动失败前提条件未准备就绪
	BlackStartFailed        = "BlackStart_FailRegulateSt" //黑启动失败告知主站黑启动失败（调控失败）
	BlackStartFailedTimeout = "BlackStart_FailTimeoutSt"  //黑启动失败告知主站黑启动失败（调控超时）
	GridConnStartReadySt    = "GridConn_StartReadySt"     //控制器通知主站可以启动并网
	GridConnStartCutKeyDG   = "GridConn_StartCutKeyDG"    //并网开始切除关键负荷与分布式电源
	GridConnStartSuccessSt  = "GridConn_SuccessSt"        //控制器通知主站并网成功
	GridConnStartFailedSt   = "GridConn_FailRegulateSt"   //并网失败告知主站微网并网失败（调控失败）
	GridConnFailTimeoutSt   = "GridConn_FailTimeoutSt"    //并网失败告知主站微网并网失败（调控超时）
	GridConnFailKeyDGSt     = "GridConn_FailCutKeyDGSt"   //并网失败告知主站微网并网失败（切除关键分布式电源失败）
	BlackStartBegin         = "BlackStart_Begin"          //开始黑启动流程

	/*=============黑启动设备相关遥信遥测点=================*/

	SwitchPos           = "SwitchPos"             //开关位置，用于判断设备是否闭合
	SwitchVoltage       = "Ua/Uab1"               // 开关电压
	Ux                  = "Ua/Uab1"               //10kv系统侧电压
	Um                  = "Ub/Ubc1"               //10千伏微网侧电压（一般Uab是电源侧，Ubc是负荷侧）
	Ug                  = "LinV_phsAB"            //储能母线电压(暂取储能交流AB线电压)
	DiffUx              = "Diff_Ux"               //7405压差(kv)
	BreakerTotw         = "TotW"                  // 塑壳总功率
	BreakerOffCmd       = "CSWI_OpOpn"            //塑壳分闸遥控点
	BreakerOnCmd        = "CSWI_OpCls"            //塑壳合闸遥控点
	PvShutdownCmd       = "SE_Sw"                 //光伏关机遥控点
	PVLimSwitchCtl      = "SE_LimCtl"             //光伏限流开关遥控点
	PVLimPowerValue     = "P_LimVal"              //光伏限流功率值遥调点
	StorageConstructCmd = "RunMode"               //储能构网设置点
	StoragePSet         = "PhW_Set"               //储能构网有功设置点
	StorageFSet         = "HzVSet_OffGrid"        //储能构网频率设置点
	StorageShutdownCmd  = "PowOn_Off"             //储能关机遥控点
	StorageSynEnableCmd = "BlackStart_Syn_Enable" //储能同步使能遥控点
	StorageRestartCmd   = "Restart"               //储能复归遥控点
	StorageVSGMOD       = "VSGMod_Center"         //储能VSG运行模式遥信点
	StorageCommStatus   = "Comm_Failure"          //储能通信状态遥信点
	StorageTiaoYaCmd    = "PhVSet_OffGrid"        //储能调压点:离网交流输出电压定值
	PvTotw              = "TotW"                  // 光伏总功率

	/*==============黑启动步骤枚举========================*/

	FaultBegins         = "FaultBegins" //主步骤枚举
	BlackStartCutOff    = "CutOff"      //黑启动步骤1切除
	BlackStartConstruct = "Construct"   //黑启动步骤2构网
	BlackStartRecover   = "Recover"     //黑启动步骤3恢复
	BlackStartTiaoYa    = "TiaoYa"      //并网步骤调压
	BlackStartDelay     = "Delay"       //并网步骤延时5秒
	BlackStartJudge     = "Judge"       //并网步骤判断并网是否成功
	BlackStartReport    = "Report"      //并网步骤上报并网失败指令

	/*==============任务类型枚举========================*/
	// TaskTypeOffGrid 离网黑启动任务类型（写 t_black_start_history.task_type 字段）
	TaskTypeOffGrid = "OFFGRID"
	// TaskTypeOnGrid 并网黑启动任务类型（写 t_black_start_history.task_type 字段）
	TaskTypeOnGrid = "ONGRID"

	BlackStartCutOffHeavyLoads        = "BlackStartCutOffHeavyLoads"        //切除大负荷
	BlackStartCutOffDistributedPower  = "BlackStartCutOffDistributedPower"  //切除分布式电源
	BlackStartRestoreHeavyLoads       = "BlackStartRestoreHeavyLoads"       //恢复大负荷
	BlackStartRestoreDistributedPower = "BlackStartRestoreDistributedPower" //恢复分布式电源
	BlackStartConstructDetail         = "BlackStartConstructDetail"         //构网详情
	BlackStartTiaoYaDetail            = "BlackStartTiaoYaDetail"            //调压详情

	/*==============黑启动消息主题管理=============================*/

	UBLACKSTART_OFFGRID       = "/UIOT/UBLACKSTART_OFFGRID"       //离网给前端发主题
	UBLACKSTART_Removal       = "/UIOT/UBLACKSTART_Removal"       //切除给前端发主题
	UBLACKSTART_Construct     = "/UIOT/UBLACKSTART_Construct"     //构网给前端发主题
	UBLACKSTART_Recover       = "/UIOT/UBLACKSTART_Recover"       //恢复给前端发主题
	UBLACKSTART_ONGRID        = "/UIOT/UBLACKSTART_ONGRID"        //并网给前端发主题
	UBLACKSTART_ONGRID_ADJUST = "/UIOT/UBLACKSTART_ONGRID_ADJUST" //并网调压给前端发主题

	PW_GRID_ACQ_YKRSP = "PW_GRID_ACQ_YKRSP" //回复转发规约服务

	/*===============黑启动流程状态==================*/

	DuringOffGrid = "DuringOffGrid" //离网运行中
	AutoBalance   = "AutoBalance"   //自平衡运行中
	DuringOnGrid  = "DuringOnGrid"  //并网进行中
	Finished      = "Finished"      //流程已结束

)
