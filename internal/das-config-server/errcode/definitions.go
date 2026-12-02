// Selected numbers from the reviewed catalog; only actually migrated codes are installed.
package errcode

import "git.utapp.cn/das-go/internal/pkg/messages"

const (
	AlarmErrLevelRecordNotFound                       = 200115
	AcqErrImportRowsInvalid                           = 200303
	ImportErrRowIDRequired                            = 200714
	ImportErrRowMRIDRequired                          = 200715
	ImportErrRowNameRequired                          = 200716
	ImportErrRowValueFormatInvalid                    = 200717
	AutobalanceErrHistoryQueryFailed                  = 200805
	ControlErrRequestFailed                           = 200417
	ImportErrFieldRequired                            = 200719
	ImportErrFieldTooLong                             = 200720
	AlarmErrStatisticsQueryFailed                     = 200123
	AlarmErrEquipmentSmallTypesRequired               = 200124
	AlarmErrCalculationMeasurementAlarmDuplicate      = 200101
	AlarmErrCalculationStatusAlarmDuplicate           = 200102
	AlarmErrCategoryConflict                          = 200103
	AlarmErrCategoryDeleteFailed                      = 200104
	AlarmErrCategoryDimensionsRequired                = 200105
	AlarmErrCategoryDuplicate                         = 200106
	AlarmErrCategoryNotFound                          = 200107
	AlarmErrCategoryRequired                          = 200108
	AlarmErrCategorySaveFailed                        = 200109
	AlarmErrCustomerMRIDListRequired                  = 200110
	AlarmErrDistributionAreaIDListRequired            = 200111
	AlarmErrEquipmentTypeIDRequired                   = 200113
	AlarmErrLevelDuplicate                            = 200114
	AlarmErrPageFormatInvalid                         = 200116
	AlarmErrPageSizeFormatInvalid                     = 200117
	AlarmErrPaginationAndEquipmentTypeRequired        = 200118
	AlarmErrRelatedPointAlarmTypeRequired             = 200119
	AlarmErrRuleDeleteIDListRequired                  = 200120
	AlarmErrRuleDuplicate                             = 200121
	AlarmErrRuleNotFound                              = 200122
	BlackstartErrDistributionAreaMissing              = 200201
	BlackstartErrInitialEquipmentNotFound             = 200202
	BlackstartErrMicrogridMissing                     = 200203
	BlackstartErrMoldedCaseDeviceMissing              = 200204
	BlackstartErrQueryMRIDRequired                    = 200205
	AcqErrRTUNotFound                                 = 200302
	AcqErrPointDuplicate                              = 200311
	AcqErrTransmitChannelDuplicate                    = 200316
	AcqErrTransmitRTUNameDuplicate                    = 200317
	ControlErrCallDataRequired                        = 200401
	ControlErrControlDataRequired                     = 200402
	ControlErrControlDeviceNotFound                   = 200403
	ControlErrControlPointMRIDListRequired            = 200404
	ControlErrControlPointMRIDRequired                = 200405
	ControlErrControlRTUNotFound                      = 200406
	ControlErrDeviceMRIDListRequired                  = 200408
	ControlErrMeasurementParametersRequired           = 200409
	ControlErrOperationUnsupported                    = 200410
	ControlErrOperatorRequired                        = 200411
	ControlErrParameterDataRequired                   = 200412
	ControlErrRequestUUIDRequired                     = 200414
	ControlErrSetpointDataRequired                    = 200415
	ControlErrSetpointMRIDRequired                    = 200416
	EquipmentErrDetailsQueryFailed                    = 200504
	EquipmentErrMRIDOrNameDuplicate                   = 200515
	EquipmentErrParentEquipmentHasCustomer            = 200517
	EquipmentErrSmallTypeHasEquipment                 = 200520
	EquipmentErrTransformerNotFound                   = 200526
	EquipmentErrTypeHasSmallType                      = 200527
	HistoryErrMaximumPointCountInvalid                = 200604
	HistoryErrQueryFailed                             = 200606
	HistoryErrStatisticsQueryFailed                   = 200608
	HistoryErrTimeOrderInvalid                        = 200609
	ImportErrDataListRequired                         = 200701
	ImportErrGlossaryRowAlarmTypeInvalid              = 200705
	ImportErrGlossaryRowIDInvalid                     = 200706
	ImportErrGlossaryRowTermRequired                  = 200707
	ImportErrGlossaryRowTypeInvalid                   = 200708
	ImportErrHeaderColumnCountMismatch                = 200709
	ImportErrHeaderMismatch                           = 200710
	ImportErrNameConflictWithExisting                 = 200712
	ImportErrNameDuplicateInFile                      = 200713
	LedgerErrEdgeDeviceNotFound                       = 200901
	LedgerErrLedgerDataNotFound                       = 200903
	LedgerErrLedgerPropertiesRequired                 = 200904
	LedgerErrLedgerTemplateNotFound                   = 200905
	LedgerErrNewLedgerGenerateFailed                  = 200906
	LedgerErrOldLedgerParseFailed                     = 200907
	LedgerErrReportSaveFailed                         = 200908
	MicrogridErrMicrogridIDRequired                   = 201001
	MicrogridErrStrategyListRequired                  = 201002
	MonitorErrBreakerStatusQueryFailed                = 201101
	MonitorErrDistributionAreaOperationQueryFailed    = 201102
	MonitorErrDistributionAreaStatusQueryFailed       = 201103
	MonitorErrDistributionAreaTypeQueryFailed         = 201104
	MonitorErrDistributionFlexibilityQueryFailed      = 201105
	MonitorErrDistributionOperationQueryFailed        = 201106
	MonitorErrElectricityUserStatusQueryFailed        = 201107
	MonitorErrEquipmentFiveValuesQueryFailed          = 201108
	MonitorErrFlexibilityQueryFailed                  = 201109
	MonitorErrGridConnectionCurveQueryFailed          = 201110
	MonitorErrLineOperationQueryFailed                = 201111
	MonitorErrLineStatusQueryFailed                   = 201112
	MonitorErrLineVoltageComplianceQueryFailed        = 201113
	MonitorErrMRIDRequired                            = 201114
	MonitorErrMicrogridOverviewQueryFailed            = 201115
	MonitorErrMicrogridPowerCurveQueryFailed          = 201116
	MonitorErrMicrogridRealtimeQueryFailed            = 201117
	MonitorErrMiniGridEnergyCostQueryFailed           = 201118
	MonitorErrMiniGridEquipmentQueryFailed            = 201119
	MonitorErrMiniGridRealtimeQueryFailed             = 201120
	MonitorErrOutageDataQueryFailed                   = 201121
	MonitorErrQueryParametersRequired                 = 201122
	MonitorErrRadioAreaMRIDRequired                   = 201123
	MonitorErrRealtimeCalculationQueryFailed          = 201124
	MonitorErrRealtimeCounterQueryFailed              = 201125
	MonitorErrRealtimeIndicationQueryFailed           = 201126
	MonitorErrRealtimeMeasurementQueryFailed          = 201127
	MonitorErrRealtimeStatisticsQueryFailed           = 201128
	MonitorErrRealtimeTypeInvalid                     = 201129
	MonitorErrStrategyDetailsQueryFailed              = 201130
	MonitorErrSubregionHasNoDistributionArea          = 201131
	MonitorErrSubregionMRIDRequired                   = 201132
	MonitorErrTransformerVoltageComplianceQueryFailed = 201133
	ResourcesErrCustomerMRIDOrNameDuplicate           = 201201
	ResourcesErrCustomerNotFound                      = 201202
	ResourcesErrCustomerTypeHasCustomer               = 201203
	ResourcesErrDistributionAreaHasNoCustomer         = 201204
	ResourcesErrDistributionAreaMRIDOrNameDuplicate   = 201205
	ResourcesErrDistributionAreaTypeHasArea           = 201206
	ResourcesErrFeederMRIDOrNameDuplicate             = 201207
	ResourcesErrFeederSourceConflict                  = 201208
	ResourcesErrFeederTypeHasFeeder                   = 201209
	ResourcesErrGraphDistributionAreaNotFound         = 201210
	ResourcesErrGraphFeederNotFound                   = 201211
	ResourcesErrGraphStationNotFound                  = 201212
	ResourcesErrGraphTypeNotFound                     = 201213
	ResourcesErrRegionHasEquipment                    = 201214
	ResourcesErrRegionHasSubregion                    = 201215
	ResourcesErrRegionSourceConflict                  = 201218
	ResourcesErrRoleRequired                          = 201219
	ResourcesErrRoleSubregionRequired                 = 201220
	ResourcesErrStationMRIDOrNameDuplicate            = 201221
	ResourcesErrStationNotFound                       = 201222
	ResourcesErrStationSourceConflict                 = 201223
	ResourcesErrSubregionHasStation                   = 201224
	ResourcesErrSubregionMRIDDuplicate                = 201226
	ResourcesErrSubregionNameDuplicate                = 201227
	ResourcesErrSubregionSourceConflict               = 201228
	ResourcesErrSubregionTypeHasRegion                = 201229
	ResourcesErrSupplyAreaParentMismatch              = 201230
	ResourcesErrSupplyAreaTypeHasSupplyArea           = 201231
	ScadaErrAlarmTypeInvalid                          = 201304
	ScadaErrAnalogAlarmMRIDDuplicate                  = 201307
	ScadaErrAnalogAlarmMRIDRequired                   = 201308
	ScadaErrAnalogHasControlPoint                     = 201313
	ScadaErrAnalogHasSetpoint                         = 201314
	ScadaErrAnalogTypeNameDuplicate                   = 201321
	ScadaErrControlMRIDDuplicate                      = 201330
	ScadaErrGlossaryMeasurementTypeMissing            = 201338
	ScadaErrSetpointMRIDDuplicate                     = 201345
	ScadaErrStatusAlarmMRIDDuplicate                  = 201346
	ScadaErrStatusAlarmMRIDRequired                   = 201347
	StatisticsErrPVOrTransformerTypeMissing           = 201401
	StatisticsErrRegionDistributionAreaMissing        = 201402
	StatisticsErrRegionStorageMissing                 = 201403
	StatisticsErrRegionUserMissing                    = 201404
	StatisticsErrRequestParametersRequired            = 201405
	StatisticsErrStorageTypeMissing                   = 201406
	EquipmentErrQueryParametersInvalid                = 200531
	EquipmentErrListQueryFailed                       = 200532
	AlarmErrDistributionAreaIDRequired                = 200112
	AcqErrChannelConfigExists                         = 200301
	AcqErrChannelNameRequired                         = 200304
	AcqErrChannelHasRTU                               = 200305
	AcqErrChannelNameDuplicate                        = 200306
	AcqErrEquipmentMRIDRequired                       = 200307
	AcqErrIDListRequired                              = 200308
	AcqErrMRIDListRequired                            = 200309
	AcqErrPointBatchAddFailed                         = 200310
	AcqErrPointListRequired                           = 200312
	AcqErrPointNotFound                               = 200313
	AcqErrProtocolIDInvalid                           = 200314
	AcqErrRTURequired                                 = 200315
	EquipmentErrAddFailed                             = 200501
	EquipmentErrAssetListRequired                     = 200502
	EquipmentErrDeleteIDListRequired                  = 200503
	EquipmentErrEquipmentDataRequired                 = 200505
	EquipmentErrEquipmentIDListRequired               = 200506
	EquipmentErrEquipmentIDRequired                   = 200507
	EquipmentErrEquipmentListRequired                 = 200508
	EquipmentErrEquipmentNotFound                     = 200509
	EquipmentErrEquipmentStationNotFound              = 200510
	EquipmentErrEquipmentSubregionNotFound            = 200511
	EquipmentErrEquipmentTypeNotFound                 = 200512
	EquipmentErrFeederMRIDRequired                    = 200513
	EquipmentErrLedgerModelListRequired               = 200514
	EquipmentErrModelSmallTypeNotFound                = 200516
	EquipmentErrParentEquipmentNotFound               = 200518
	EquipmentErrRTUGroupUnavailable                   = 200519
	EquipmentErrSmallTypeIDRequired                   = 200521
	EquipmentErrSmallTypeListRequired                 = 200522
	EquipmentErrSmallTypeNotFound                     = 200523
	EquipmentErrStationAndParentMRIDRequired          = 200524
	EquipmentErrSyncInProgress                        = 200525
	EquipmentErrTypeListRequired                      = 200528
	EquipmentErrUpdateFailed                          = 200529
	EquipmentErrUpdateIDListRequired                  = 200530
	HistoryErrDeviceMRIDListRequired                  = 200601
	HistoryErrEndTimestampInvalid                     = 200602
	HistoryErrFeederIDRequired                        = 200603
	HistoryErrPowerSourceIDRequired                   = 200605
	HistoryErrStartTimestampInvalid                   = 200607
	HistoryErrTimeRangeRequired                       = 200610
	HistoryErrStartTimeInvalid                        = 200611
	HistoryErrEndTimeInvalid                          = 200612
	ImportErrFileFormatInvalid                        = 200702
	ImportErrFileRequired                             = 200703
	ImportErrFileUploadFailed                         = 200704
	ImportErrImportUnsupported                        = 200711
	AutobalanceErrMicrogridMRIDRequired               = 200801
	AutobalanceErrPageInvalid                         = 200802
	AutobalanceErrPageSizeInvalid                     = 200803
	LedgerErrEquipmentAndControlTypeRequired          = 200902
	ResourcesErrRegionMRIDRequired                    = 201216
	ResourcesErrRegionOrSubregionNameRequired         = 201217
	ResourcesErrSubregionIDRequired                   = 201225
	ResourcesErrGraphDataTypeInvalid                  = 201232
	ScadaErrAcquisitionControlUpdateFailed            = 201301
	ScadaErrAcquisitionCounterUpdateFailed            = 201302
	ScadaErrAlarmConfigRequired                       = 201303
	ScadaErrAnalogAlarmAddFailed                      = 201305
	ScadaErrAnalogAlarmDeleteFailed                   = 201306
	ScadaErrAnalogAlarmUpdateFailed                   = 201309
	ScadaErrAnalogGlossaryClearFailed                 = 201310
	ScadaErrAnalogGlossarySaveFailed                  = 201311
	ScadaErrAnalogGlossaryUpdateFailed                = 201312
	ScadaErrAnalogTypeDataRequired                    = 201315
	ScadaErrAnalogTypeDeleteFailed                    = 201316
	ScadaErrAnalogTypeDescriptionRequired             = 201317
	ScadaErrAnalogTypeIDInvalid                       = 201318
	ScadaErrAnalogTypeIDMustBeEmpty                   = 201319
	ScadaErrAnalogTypeIDRequired                      = 201320
	ScadaErrAnalogTypeNameRequired                    = 201322
	ScadaErrAnalogTypeSaveFailed                      = 201323
	ScadaErrAnalogTypeUpdateFailed                    = 201324
	ScadaErrCalculationConfigNotFound                 = 201325
	ScadaErrControlConfigUpdateFailed                 = 201326
	ScadaErrControlGlossaryClearFailed                = 201327
	ScadaErrControlGlossarySaveFailed                 = 201328
	ScadaErrControlGlossaryUpdateFailed               = 201329
	ScadaErrControlTypeDataRequired                   = 201331
	ScadaErrControlTypeDescriptionRequired            = 201332
	ScadaErrControlTypeIDMustBeEmpty                  = 201333
	ScadaErrControlTypeIDRequired                     = 201334
	ScadaErrControlTypeNameRequired                   = 201335
	ScadaErrControlTypeSaveFailed                     = 201336
	ScadaErrControlTypeUpdateFailed                   = 201337
	ScadaErrGlossaryValueDuplicate                    = 201339
	ScadaErrIDListRequired                            = 201340
	ScadaErrMRIDListRequired                          = 201341
	ScadaErrMRIDRequired                              = 201342
	ScadaErrPointParametersIncomplete                 = 201343
	ScadaErrSetpointConfigUpdateFailed                = 201344
	ScadaErrStatusGlossaryClearFailed                 = 201348
	ScadaErrStatusGlossarySaveFailed                  = 201349
	ScadaErrStatusTypeDataRequired                    = 201350
	ScadaErrStatusTypeDeleteFailed                    = 201351
	ScadaErrStatusTypeDescriptionRequired             = 201352
	ScadaErrStatusTypeIDRequired                      = 201353
	ScadaErrStatusTypeNameRequired                    = 201354
	ScadaErrStatusTypeSaveFailed                      = 201355
	ScadaErrStatusTypeUpdateFailed                    = 201356
	ScadaErrUpdateFieldsRequired                      = 201357
)

var definitions = []messages.Definition{
	{Code: AlarmErrDistributionAreaIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AcqErrChannelConfigExists, Owner: "das-config-server", HTTPStatus: 409},
	{Code: AcqErrChannelNameRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AcqErrChannelHasRTU, Owner: "das-config-server", HTTPStatus: 409},
	{Code: AcqErrChannelNameDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: AcqErrEquipmentMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AcqErrIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AcqErrMRIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AcqErrPointBatchAddFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: AcqErrPointListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AcqErrPointNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: AcqErrProtocolIDInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AcqErrRTURequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrAddFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: EquipmentErrAssetListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrDeleteIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrEquipmentDataRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrEquipmentIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrEquipmentIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrEquipmentListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrEquipmentNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: EquipmentErrEquipmentStationNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: EquipmentErrEquipmentSubregionNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: EquipmentErrEquipmentTypeNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: EquipmentErrFeederMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrLedgerModelListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrModelSmallTypeNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: EquipmentErrParentEquipmentNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: EquipmentErrRTUGroupUnavailable, Owner: "das-config-server", HTTPStatus: 409},
	{Code: EquipmentErrSmallTypeIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrSmallTypeListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrSmallTypeNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: EquipmentErrStationAndParentMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrSyncInProgress, Owner: "das-config-server", HTTPStatus: 409},
	{Code: EquipmentErrTypeListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: EquipmentErrUpdateIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: HistoryErrDeviceMRIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: HistoryErrEndTimestampInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: HistoryErrFeederIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: HistoryErrPowerSourceIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: HistoryErrStartTimestampInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: HistoryErrTimeRangeRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: HistoryErrStartTimeInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: HistoryErrEndTimeInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ImportErrFileFormatInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ImportErrFileRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ImportErrFileUploadFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ImportErrImportUnsupported, Owner: "das-config-server", HTTPStatus: 501},
	{Code: AutobalanceErrMicrogridMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AutobalanceErrPageInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AutobalanceErrPageSizeInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: LedgerErrEquipmentAndControlTypeRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ResourcesErrRegionMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ResourcesErrRegionOrSubregionNameRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ResourcesErrSubregionIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ResourcesErrGraphDataTypeInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrAcquisitionControlUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrAcquisitionCounterUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrAlarmConfigRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrAnalogAlarmAddFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrAnalogAlarmDeleteFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrAnalogAlarmUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrAnalogGlossaryClearFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrAnalogGlossarySaveFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrAnalogGlossaryUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrAnalogTypeDataRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrAnalogTypeDeleteFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrAnalogTypeDescriptionRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrAnalogTypeIDInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrAnalogTypeIDMustBeEmpty, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrAnalogTypeIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrAnalogTypeNameRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrAnalogTypeSaveFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrAnalogTypeUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrCalculationConfigNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: ScadaErrControlConfigUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrControlGlossaryClearFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrControlGlossarySaveFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrControlGlossaryUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrControlTypeDataRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrControlTypeDescriptionRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrControlTypeIDMustBeEmpty, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrControlTypeIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrControlTypeNameRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrControlTypeSaveFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrControlTypeUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrGlossaryValueDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ScadaErrIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrMRIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrPointParametersIncomplete, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrSetpointConfigUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrStatusGlossaryClearFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrStatusGlossarySaveFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrStatusTypeDataRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrStatusTypeDeleteFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrStatusTypeDescriptionRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrStatusTypeIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrStatusTypeNameRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrStatusTypeSaveFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrStatusTypeUpdateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ScadaErrUpdateFieldsRequired, Owner: "das-config-server", HTTPStatus: 400},

	{Code: AlarmErrCalculationMeasurementAlarmDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: AlarmErrCalculationStatusAlarmDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: AlarmErrCategoryConflict, Owner: "das-config-server", HTTPStatus: 409},
	{Code: AlarmErrCategoryDeleteFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: AlarmErrCategoryDimensionsRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AlarmErrCategoryDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: AlarmErrCategoryNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: AlarmErrCategoryRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AlarmErrCategorySaveFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: AlarmErrCustomerMRIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AlarmErrDistributionAreaIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AlarmErrEquipmentTypeIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AlarmErrLevelDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: AlarmErrPageFormatInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AlarmErrPageSizeFormatInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AlarmErrPaginationAndEquipmentTypeRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AlarmErrRelatedPointAlarmTypeRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AlarmErrRuleDeleteIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AlarmErrRuleDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: AlarmErrRuleNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: BlackstartErrDistributionAreaMissing, Owner: "das-config-server", HTTPStatus: 404},
	{Code: BlackstartErrInitialEquipmentNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: BlackstartErrMicrogridMissing, Owner: "das-config-server", HTTPStatus: 404},
	{Code: BlackstartErrMoldedCaseDeviceMissing, Owner: "das-config-server", HTTPStatus: 404},
	{Code: BlackstartErrQueryMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: AcqErrRTUNotFound, Owner: "das-config-server", HTTPStatus: 404, Params: map[string]messages.ParamType{"RtuMrid": messages.StringParam}},
	{Code: AcqErrPointDuplicate, Owner: "das-config-server", HTTPStatus: 409, Params: map[string]messages.ParamType{"RtuMrid": messages.StringParam, "PointNo": messages.IntParam}},
	{Code: AcqErrTransmitChannelDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: AcqErrTransmitRTUNameDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ControlErrCallDataRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrControlDataRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrControlDeviceNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: ControlErrControlPointMRIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrControlPointMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrControlRTUNotFound, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ControlErrDeviceMRIDListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrMeasurementParametersRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrOperationUnsupported, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrOperatorRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrParameterDataRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrRequestUUIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrSetpointDataRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ControlErrSetpointMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrDetailsQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: EquipmentErrMRIDOrNameDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: EquipmentErrParentEquipmentHasCustomer, Owner: "das-config-server", HTTPStatus: 409, Params: map[string]messages.ParamType{"EquipmentName": messages.StringParam, "ParentName": messages.StringParam}},
	{Code: EquipmentErrSmallTypeHasEquipment, Owner: "das-config-server", HTTPStatus: 409},
	{Code: EquipmentErrTransformerNotFound, Owner: "das-config-server", HTTPStatus: 404, Params: map[string]messages.ParamType{"TransformerName": messages.StringParam}},
	{Code: EquipmentErrTypeHasSmallType, Owner: "das-config-server", HTTPStatus: 409},
	{Code: HistoryErrMaximumPointCountInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: HistoryErrQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: HistoryErrStatisticsQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: HistoryErrTimeOrderInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ImportErrDataListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ImportErrGlossaryRowAlarmTypeInvalid, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Row": messages.IntParam}},
	{Code: ImportErrGlossaryRowIDInvalid, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Row": messages.IntParam}},
	{Code: ImportErrGlossaryRowTermRequired, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Row": messages.IntParam}},
	{Code: ImportErrGlossaryRowTypeInvalid, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Row": messages.IntParam}},
	{Code: ImportErrHeaderColumnCountMismatch, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"ExpectedCount": messages.IntParam, "ActualCount": messages.IntParam}},
	{Code: ImportErrHeaderMismatch, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Column": messages.IntParam}},
	{Code: ImportErrNameConflictWithExisting, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ImportErrNameDuplicateInFile, Owner: "das-config-server", HTTPStatus: 409, Params: map[string]messages.ParamType{"Name": messages.StringParam}},
	{Code: LedgerErrEdgeDeviceNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: LedgerErrLedgerDataNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: LedgerErrLedgerPropertiesRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: LedgerErrLedgerTemplateNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: LedgerErrNewLedgerGenerateFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: LedgerErrOldLedgerParseFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: LedgerErrReportSaveFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MicrogridErrMicrogridIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: MicrogridErrStrategyListRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: MonitorErrBreakerStatusQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrDistributionAreaOperationQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrDistributionAreaStatusQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrDistributionAreaTypeQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrDistributionFlexibilityQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrDistributionOperationQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrElectricityUserStatusQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrEquipmentFiveValuesQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrFlexibilityQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrGridConnectionCurveQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrLineOperationQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrLineStatusQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrLineVoltageComplianceQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: MonitorErrMicrogridOverviewQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrMicrogridPowerCurveQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrMicrogridRealtimeQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrMiniGridEnergyCostQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrMiniGridEquipmentQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrMiniGridRealtimeQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrOutageDataQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrQueryParametersRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: MonitorErrRadioAreaMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: MonitorErrRealtimeCalculationQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrRealtimeCounterQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrRealtimeIndicationQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrRealtimeMeasurementQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrRealtimeStatisticsQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrRealtimeTypeInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: MonitorErrStrategyDetailsQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: MonitorErrSubregionHasNoDistributionArea, Owner: "das-config-server", HTTPStatus: 404},
	{Code: MonitorErrSubregionMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: MonitorErrTransformerVoltageComplianceQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ResourcesErrCustomerMRIDOrNameDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrCustomerNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: ResourcesErrCustomerTypeHasCustomer, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrDistributionAreaHasNoCustomer, Owner: "das-config-server", HTTPStatus: 404},
	{Code: ResourcesErrDistributionAreaMRIDOrNameDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrDistributionAreaTypeHasArea, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrFeederMRIDOrNameDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrFeederSourceConflict, Owner: "das-config-server", HTTPStatus: 409, Params: map[string]messages.ParamType{"Name": messages.StringParam, "ExistingID": messages.StringParam, "IncomingID": messages.StringParam}},
	{Code: ResourcesErrFeederTypeHasFeeder, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrGraphDistributionAreaNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: ResourcesErrGraphFeederNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: ResourcesErrGraphStationNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: ResourcesErrGraphTypeNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: ResourcesErrRegionHasEquipment, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrRegionHasSubregion, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrRegionSourceConflict, Owner: "das-config-server", HTTPStatus: 409, Params: map[string]messages.ParamType{"Name": messages.StringParam, "ExistingID": messages.StringParam, "IncomingID": messages.StringParam}},
	{Code: ResourcesErrRoleRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ResourcesErrRoleSubregionRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ResourcesErrStationMRIDOrNameDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrStationNotFound, Owner: "das-config-server", HTTPStatus: 404},
	{Code: ResourcesErrStationSourceConflict, Owner: "das-config-server", HTTPStatus: 409, Params: map[string]messages.ParamType{"Name": messages.StringParam, "ExistingID": messages.StringParam, "IncomingID": messages.StringParam}},
	{Code: ResourcesErrSubregionHasStation, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrSubregionMRIDDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrSubregionNameDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrSubregionSourceConflict, Owner: "das-config-server", HTTPStatus: 409, Params: map[string]messages.ParamType{"Name": messages.StringParam, "ExistingID": messages.StringParam, "IncomingID": messages.StringParam}},
	{Code: ResourcesErrSubregionTypeHasRegion, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrSupplyAreaParentMismatch, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ResourcesErrSupplyAreaTypeHasSupplyArea, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ScadaErrAlarmTypeInvalid, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"AlarmType": messages.IntParam}},
	{Code: ScadaErrAnalogAlarmMRIDDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ScadaErrAnalogAlarmMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: ScadaErrAnalogHasControlPoint, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ScadaErrAnalogHasSetpoint, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ScadaErrAnalogTypeNameDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ScadaErrControlMRIDDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ScadaErrGlossaryMeasurementTypeMissing, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ScadaErrSetpointMRIDDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ScadaErrStatusAlarmMRIDDuplicate, Owner: "das-config-server", HTTPStatus: 409},
	{Code: ScadaErrStatusAlarmMRIDRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: StatisticsErrPVOrTransformerTypeMissing, Owner: "das-config-server", HTTPStatus: 409},
	{Code: StatisticsErrRegionDistributionAreaMissing, Owner: "das-config-server", HTTPStatus: 404},
	{Code: StatisticsErrRegionStorageMissing, Owner: "das-config-server", HTTPStatus: 404},
	{Code: StatisticsErrRegionUserMissing, Owner: "das-config-server", HTTPStatus: 404},
	{Code: StatisticsErrRequestParametersRequired, Owner: "das-config-server", HTTPStatus: 400},
	{Code: StatisticsErrStorageTypeMissing, Owner: "das-config-server", HTTPStatus: 409},
	{Code: EquipmentErrQueryParametersInvalid, Owner: "das-config-server", HTTPStatus: 400},
	{Code: EquipmentErrListQueryFailed, Owner: "das-config-server", HTTPStatus: 500},

	{Code: AlarmErrLevelRecordNotFound, Owner: "das-config-server", HTTPStatus: 404, Params: map[string]messages.ParamType{"ID": messages.StringParam}},
	{Code: AcqErrImportRowsInvalid, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Count": messages.IntParam}},
	{Code: ImportErrRowIDRequired, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Row": messages.IntParam}},
	{Code: ImportErrRowMRIDRequired, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Row": messages.IntParam}},
	{Code: ImportErrRowNameRequired, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Row": messages.IntParam}},
	{Code: ImportErrRowValueFormatInvalid, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Row": messages.IntParam}},
	{Code: AutobalanceErrHistoryQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ControlErrRequestFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: ImportErrFieldRequired, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Field": messages.StringParam}},
	{Code: ImportErrFieldTooLong, Owner: "das-config-server", HTTPStatus: 400, Params: map[string]messages.ParamType{"Field": messages.StringParam, "Limit": messages.IntParam}},
	{Code: AlarmErrStatisticsQueryFailed, Owner: "das-config-server", HTTPStatus: 500},
	{Code: AlarmErrEquipmentSmallTypesRequired, Owner: "das-config-server", HTTPStatus: 400},
}
