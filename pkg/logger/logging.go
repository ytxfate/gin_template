package logger

import (
	"go.uber.org/zap"
)

func Debug(msg string, fields ...zap.Field) {
	GetLogger().Debug(msg, fields...)
}

func Info(msg string, fields ...zap.Field) {
	GetLogger().Info(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	GetLogger().Warn(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	GetLogger().Error(msg, fields...)
}

func DPanic(msg string, fields ...zap.Field) {
	GetLogger().DPanic(msg, fields...)
}

func Panic(msg string, fields ...zap.Field) {
	GetLogger().Panic(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
	GetLogger().Fatal(msg, fields...)
}

func Debugf(template string, args ...interface{}) {
	GetLogger().Sugar().Debugf(template, args...)
}

func Infof(template string, args ...interface{}) {
	GetLogger().Sugar().Infof(template, args...)
}

func Warnf(template string, args ...interface{}) {
	GetLogger().Sugar().Warnf(template, args...)
}

func Errorf(template string, args ...interface{}) {
	GetLogger().Sugar().Errorf(template, args...)
}

func DPanicf(template string, args ...interface{}) {
	GetLogger().Sugar().DPanicf(template, args...)
}

func Panicf(template string, args ...interface{}) {
	GetLogger().Sugar().Panicf(template, args...)
}

func Fatalf(template string, args ...interface{}) {
	GetLogger().Sugar().Fatalf(template, args...)
}

var logNamedMapping = make(map[string]*zap.Logger)

func GetNamedLog(name string) *zap.Logger {
	log, ok := logNamedMapping[name]
	if !ok {
		log = GetLogger().Named(name)
		logNamedMapping[name] = log
	}
	return log
}

func NDebug(name string, msg string, fields ...zap.Field) {
	GetNamedLog(name).Debug(msg, fields...)
}

func NInfo(name string, msg string, fields ...zap.Field) {
	GetNamedLog(name).Info(msg, fields...)
}

func NWarn(name string, msg string, fields ...zap.Field) {
	GetNamedLog(name).Warn(msg, fields...)
}

func NError(name string, msg string, fields ...zap.Field) {
	GetNamedLog(name).Error(msg, fields...)
}

func NDPanic(name string, msg string, fields ...zap.Field) {
	GetNamedLog(name).DPanic(msg, fields...)
}

func NPanic(name string, msg string, fields ...zap.Field) {
	GetNamedLog(name).Panic(msg, fields...)
}

func NFatal(name string, msg string, fields ...zap.Field) {
	GetNamedLog(name).Fatal(msg, fields...)
}

func NDebugf(name string, template string, args ...interface{}) {
	GetNamedLog(name).Sugar().Debugf(template, args...)
}

func NInfof(name string, template string, args ...interface{}) {
	GetNamedLog(name).Sugar().Infof(template, args...)
}

func NWarnf(name string, template string, args ...interface{}) {
	GetNamedLog(name).Sugar().Warnf(template, args...)
}

func NErrorf(name string, template string, args ...interface{}) {
	GetNamedLog(name).Sugar().Errorf(template, args...)
}

func NDPanicf(name string, template string, args ...interface{}) {
	GetNamedLog(name).Sugar().DPanicf(template, args...)
}

func NPanicf(name string, template string, args ...interface{}) {
	GetNamedLog(name).Sugar().Panicf(template, args...)
}

func NFatalf(name string, template string, args ...interface{}) {
	GetNamedLog(name).Sugar().Fatalf(template, args...)
}
