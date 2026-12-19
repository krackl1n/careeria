package conversation

import (
	"context"
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) SaveTopic(ctx context.Context, id uuid.UUID, topic string) error {
	_, err := r.client.Executor(ctx).Exec(ctx, "UPDATE public.conversations SET direct_topic=$2 WHERE id=$1 AND type='DIRECT' AND direct_topic IS DISTINCT FROM $2", id, topic)
	if err != nil {
		return repository.Errors.Translate("conversation.SaveTopic", err)
	}
	return nil
}
func (r *PostgresRepository) Topic(ctx context.Context, id uuid.UUID) (string, error) {
	var topic string
	err := r.client.Executor(ctx).QueryRow(ctx, "SELECT direct_topic FROM public.conversations WHERE id=$1 AND type='DIRECT'", id).Scan(&topic)
	if err != nil {
		return "", repository.Errors.Translate("conversation.Topic", err)
	}
	return topic, nil
}
