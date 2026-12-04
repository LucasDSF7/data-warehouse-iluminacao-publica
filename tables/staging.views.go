package tables

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func StagingViewOcorrencias(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW staging.view_ocorrencias AS
	SELECT DISTINCT ON (datahora_reclamacao, id_ocorrencia, id_atendimento)
		COALESCE(s.id_ponto_servico_atendido, s.id_ponto_servico) id_ponto_servico,
		s.datahora_reclamacao,
		s.datahora_limite_atendimento,
		s.datahora_inicio_atendimento, s.datahora_autorizacao_ocorrencia,
		s.datahora_ordem_servico, s.datahora_conclusao_atendimento,
		COALESCE(s.datahora_conclusao_atendimento, s.datahora_inicio_atendimento) datahora_atendimento,
		s.nome_reclamante, s.hash_reclamante,
		s.descricao_status_atendimento, s.descricao_motivo_atendimento,
		s.descricao_solucao_atendimento,
		CASE
			WHEN COALESCE(s.datahora_conclusao_atendimento, s.datahora_inicio_atendimento) IS NULL THEN 'Pendente atendimento'
			WHEN p.descricao_prazo = 'Avulso' THEN 'Atendimento sem prazo'
			WHEN COALESCE(s.datahora_conclusao_atendimento, s.datahora_inicio_atendimento) = s.datahora_limite_atendimento THEN p.descricao_prazo::text
			WHEN COALESCE(s.datahora_conclusao_atendimento, s.datahora_inicio_atendimento) < s.datahora_limite_atendimento THEN 'No Prazo'
			ELSE 'Fora do prazo'
		END descricao_prazo_atendimento,
		s.descricao_tipo_ocorrencia,
		s.descricao_equipe, s.id_status_ocorrencia, s.descricao_status_ocorrencia,
		s.descricao_origem_ocorrencia, s.id_ordem_servico, s.index_ordem_servico,
		s.id_atendimento, s.latitude_ocorrencia, s.longitude_ocorrencia,
		s.id_ocorrencia, s.protocolo_solicitacao,
		s.contagem_solicitacao,
		CASE
			WHEN COALESCE(s.datahora_conclusao_atendimento, s.datahora_inicio_atendimento) IS NOT NULL THEN 1
			ELSE 0
		END contagem_atendimento,
		s.sigla_prioridade_ocorrencia, s.descricao_prioridade_ocorrencia,
		s.tipo_ponto_servico,
		CASE
			WHEN s.id_reprogramacao_atual IS NOT NULL THEN 'Ocorrência reprogramada'
			ELSE 'Sem reprogramação'
		END foi_reprogramada,
		CASE
			WHEN LAG(s.descricao_status_atendimento) OVER(PARTITION BY id_ocorrencia ORDER BY datahora_reclamacao, s.id_atendimento) = 'Impossibilidade'
			THEN LAG(s.descricao_motivo_atendimento) OVER(PARTITION BY id_ocorrencia ORDER BY datahora_reclamacao, s.id_atendimento)
		END descricao_motivo_reabertura
	FROM staging.ocorrencias s
	LEFT JOIN staging.ocorrencias_prazo p ON s.id_atendimento = p.id_atendimento;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
