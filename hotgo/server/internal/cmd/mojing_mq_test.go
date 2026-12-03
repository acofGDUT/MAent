package cmd

import (
	"reflect"
	"testing"

	"hotgo/internal/model/mojingconfig"
)

func TestMojingStatusWorkerSpecsIncludesSkinDiary(t *testing.T) {
	config := mojingconfig.MQConfig{
		SkinDiary: mojingconfig.StatusConsumerConfig{Topic: "skin_diary"},
	}

	specs := mojingStatusWorkerSpecs(config)
	if len(specs) != 1 {
		t.Fatalf("len(specs) = %d, want 1", len(specs))
	}
	spec := specs[0]
	if spec.DefaultTopic != "skin_diary" || spec.DefaultEventPrefix != "skin_diary." {
		t.Fatalf("SkinDiary topic contract = %q/%q", spec.DefaultTopic, spec.DefaultEventPrefix)
	}
	if spec.ConsumerName != "hotgo-skindiary-status-consumer" || spec.ServiceDomain != "skin_diary" {
		t.Fatalf("SkinDiary projection identity = %q/%q", spec.ConsumerName, spec.ServiceDomain)
	}
	if spec.TaskType != "skin_diary" || spec.ChannelPrefix != "skin_diary" {
		t.Fatalf("SkinDiary task contract = %q/%q", spec.TaskType, spec.ChannelPrefix)
	}
}

func TestNormalizeKafkaRuntimeAddresses(t *testing.T) {
	tests := []struct {
		name  string
		value interface{}
		want  []string
	}{
		{
			name:  "single string",
			value: "127.0.0.1:9092",
			want:  []string{"127.0.0.1:9092"},
		},
		{
			name:  "comma separated string",
			value: "kafka-a:9092, kafka-b:9092",
			want:  []string{"kafka-a:9092", "kafka-b:9092"},
		},
		{
			name:  "string slice",
			value: []string{"kafka-a:9092", "kafka-b:9092"},
			want:  []string{"kafka-a:9092", "kafka-b:9092"},
		},
		{
			name:  "interface slice",
			value: []interface{}{"kafka-a:9092", "kafka-b:9092"},
			want:  []string{"kafka-a:9092", "kafka-b:9092"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeKafkaRuntimeAddresses(tt.value)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("normalizeKafkaRuntimeAddresses() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
