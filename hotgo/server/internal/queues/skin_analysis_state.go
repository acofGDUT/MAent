package queues

import (
	"context"

	"hotgo/internal/consts"
	"hotgo/internal/library/queue"
	mqlogic "hotgo/internal/logic/mojingmq"
	"hotgo/internal/logic/mojingpush"
)

var skinAnalysisStateRecorder = mqlogic.NewMemoryStateRecorder()

var SkinAnalysisState = NewSkinAnalysisStateConsumer(
	skinAnalysisStateRecorder,
	mojingpush.NewFakeCentrifugePublisher(mojingpush.FakeCentrifugeConfig{MaxAttempts: 3}),
)

type qSkinAnalysisState struct {
	ingress *mqlogic.SkinAnalysisStateIngress
}

func NewSkinAnalysisStateConsumer(recorder mqlogic.StateRecorder, publisher ...mojingpush.Publisher) *qSkinAnalysisState {
	return &qSkinAnalysisState{
		ingress: mqlogic.NewSkinAnalysisStateIngress(recorder, publisher...),
	}
}

func (q *qSkinAnalysisState) GetTopic() string {
	return consts.QueueSkinAnalysisTopic
}

func (q *qSkinAnalysisState) Handle(ctx context.Context, mqMsg queue.MqMsg) error {
	return q.ingress.Handle(ctx, mqMsg.Body)
}
