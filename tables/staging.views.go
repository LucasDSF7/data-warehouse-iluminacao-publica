package tables

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func StagingViewOcorrencias(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW staging.view_ocorrencias AS
		WITH impossibilidade_anterior AS (
			SELECT DISTINCT s.id_ocorrencia, s.id_atendimento, f.descricao_motivo_atendimento descricao_motivo_reabertura
			FROM staging.ocorrencias s
			JOIN LATERAL (
				SELECT f.id_ocorrencia, f.id_atendimento, smsa.descricao_motivo_atendimento
				FROM dw.accfact_ocorrencias_ip f
				LEFT JOIN dw.dim_status_motivo_solucao_atendimento smsa
				ON smsa.status_motivo_solucao_key = f.status_motivo_solucao_key
				WHERE f.id_atendimento < COALESCE(s.id_atendimento, 9223372036854775807)
				AND f.id_ocorrencia = s.id_ocorrencia
				AND smsa.descricao_status_atendimento = 'Impossibilidade'
				ORDER BY f.id_atendimento DESC
				LIMIT 1
			) f ON true
		)
		SELECT DISTINCT ON (s.id_ocorrencia, s.id_atendimento)
			COALESCE(s.id_ponto_servico_atendido, s.id_ponto_servico) id_ponto_servico,
			s.datahora_reclamacao,
			s.datahora_limite_atendimento,
			s.datahora_inicio_atendimento, s.datahora_autorizacao_ocorrencia,
			s.datahora_ordem_servico, s.datahora_conclusao_atendimento,
			COALESCE(s.datahora_conclusao_atendimento, s.datahora_inicio_atendimento) datahora_atendimento,
			s.nome_reclamante, s.hash_reclamante,
			COALESCE(s.descricao_status_atendimento, 'Pendente atendimento') descricao_status_atendimento,
			COALESCE(s.descricao_motivo_atendimento, 'Sem motivo de atendimento') descricao_motivo_atendimento,
			COALESCE(s.descricao_solucao_atendimento, 'Sem solução') descricao_solucao_atendimento,
			CASE
				WHEN COALESCE(s.datahora_conclusao_atendimento, s.datahora_inicio_atendimento) IS NULL THEN 'Pendente atendimento'
				WHEN p.descricao_prazo = 'Avulso' THEN 'Atendimento sem prazo'
				WHEN COALESCE(s.datahora_conclusao_atendimento, s.datahora_inicio_atendimento) = s.datahora_limite_atendimento THEN
					CASE
						WHEN p.descricao_prazo = 'No Prazo' THEN 'No prazo'
						ELSE p.descricao_prazo::text
					END
				WHEN COALESCE(s.datahora_conclusao_atendimento, s.datahora_inicio_atendimento) < s.datahora_limite_atendimento THEN 'No prazo'
				ELSE 'Fora do prazo'
			END AS descricao_prazo_atendimento,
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
			COALESCE (
				CASE
					WHEN LAG(s.descricao_status_atendimento) OVER(PARTITION BY s.id_ocorrencia ORDER BY s.datahora_reclamacao, s.id_atendimento) = 'Impossibilidade'
					THEN LAG(s.descricao_motivo_atendimento) OVER(PARTITION BY s.id_ocorrencia ORDER BY s.datahora_reclamacao, s.id_atendimento)
				END,
				(
					SELECT descricao_motivo_reabertura FROM impossibilidade_anterior i WHERE i.id_ocorrencia = s.id_ocorrencia AND i.id_atendimento IS NOT DISTINCT FROM s.id_atendimento
				)
			) descricao_motivo_reabertura,
			CASE
				WHEN id_exato.id_ocorrencia IS NOT NULL THEN id_exato.id_atendimento
				WHEN id_pendente.id_ocorrencia IS NOT NULL AND s.id_atendimento IS NOT NULL THEN NULL
				WHEN s.id_atendimento IS NULL THEN NULL
				ELSE -1
			END AS id_atendimento_merge
		FROM staging.ocorrencias s
		LEFT JOIN staging.ocorrencias_prazo p ON s.id_atendimento = p.id_atendimento
		LEFT JOIN dw.accfact_ocorrencias_ip id_exato ON id_exato.id_ocorrencia = s.id_ocorrencia AND id_exato.id_atendimento = s.id_atendimento
		LEFT JOIN dw.accfact_ocorrencias_ip id_pendente ON id_pendente.id_ocorrencia = s.id_ocorrencia AND id_pendente.id_atendimento IS NULL
		WHERE s.id_ocorrencia IS NOT NULL
		ORDER BY s.id_ocorrencia, s.id_atendimento NULLS FIRST;

	
	CREATE OR REPLACE VIEW staging.view_ocorrencias_excluidas AS
	SELECT f.id_ocorrencia, f.id_atendimento, id_tipo_ocorrencia, descricao_tipo_ocorrencia,
		id_origem_ocorrencia, descricao_origem_ocorrencia, cor_rgb_origem_ocorrencia,
		id_status_ocorrencia, descricao_status_ocorrencia, sigla_prioridade_ocorrencia,
		descricao_prioridade_ocorrencia, foi_reprogramada
	FROM dw.accfact_ocorrencias_ip f
	LEFT JOIN dw.dim_tipo_origem_status_ocorrencia toso
	ON toso.tipo_origem_status_key = f.tipo_origem_status_key
	WHERE NOT EXISTS (
		SELECT 1
		FROM staging.ocorrencias s
		WHERE f.id_ocorrencia = s.id_ocorrencia
		AND s.id_atendimento IS NULL
	)
	AND f.id_atendimento IS NULL
	AND toso.descricao_status_ocorrencia <> 'Excluída';
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
