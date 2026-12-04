package transformload

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func MergeAccFactOcorrencias(dbpool *pgxpool.Pool) {
	query := `
	DELETE
	FROM staging.ocorrencias s1
	WHERE EXISTS (
		SELECT 1
		FROM staging.ocorrencias_prazo P
		WHERE s1.id_atendimento = p.id_atendimento
		AND p.descricao_prazo = 'Avulso'
	)
	AND EXISTS (
		SELECT 1
		FROM staging.view_ocorrencias s2
		WHERE s1.datahora_reclamacao = s2.datahora_reclamacao
		AND s1.id_atendimento IS DISTINCT FROM s2.id_atendimento
		AND s1.id_ocorrencia = s2.id_ocorrencia
	);

	INSERT INTO dw.dim_status_motivo_solucao_atendimento (
		descricao_status_atendimento, descricao_motivo_atendimento,
		descricao_solucao_atendimento, descricao_prazo_atendimento
	)
	SELECT DISTINCT
		COALESCE(descricao_status_atendimento, 'Pendente atendimento') descricao_status_atendimento,
		COALESCE(descricao_motivo_atendimento, 'Sem motivo de atendimento') descricao_motivo_atendimento,
		COALESCE(descricao_solucao_atendimento, 'Sem solução') descricao_solucao_atendimento,
		descricao_prazo_atendimento
	FROM staging.view_ocorrencias
	ON CONFLICT (descricao_status_atendimento, descricao_motivo_atendimento,
		descricao_solucao_atendimento, descricao_prazo_atendimento) DO NOTHING;


	INSERT INTO dw.dim_solicitante_ip (
		nome_solicitante, hash_solicitante
	)
	SELECT DISTINCT ON (hash_reclamante) nome_reclamante nome_solicitante, hash_reclamante hash_solicitante
	FROM staging.ocorrencias
	ON CONFLICT (hash_solicitante) DO NOTHING;

	INSERT INTO dw.dim_tipo_origem_status_ocorrencia (
		descricao_tipo_ocorrencia, descricao_origem_ocorrencia,
		descricao_status_ocorrencia,
		sigla_prioridade_ocorrencia, descricao_prioridade_ocorrencia,
		id_status_ocorrencia, foi_reprogramada
	)
	SELECT DISTINCT
		descricao_tipo_ocorrencia, descricao_origem_ocorrencia,
		descricao_status_ocorrencia,
		sigla_prioridade_ocorrencia, descricao_prioridade_ocorrencia,
		id_status_ocorrencia, foi_reprogramada
	FROM staging.view_ocorrencias
	ON CONFLICT (
		descricao_tipo_ocorrencia, descricao_origem_ocorrencia,
		descricao_status_ocorrencia,
		sigla_prioridade_ocorrencia, foi_reprogramada
	) DO NOTHING;

	INSERT INTO dw.dim_equipe_manutencao (
		descricao_equipe
	)
	SELECT DISTINCT descricao_equipe
	FROM staging.ocorrencias
	WHERE descricao_equipe IS NOT NULL
	ON CONFLICT (descricao_equipe) DO NOTHING;

	INSERT INTO dw.dim_ponto_servico (
		id_ponto_servico, endereco, latitude,
		longitude, cidade, bairro, logradouro_eixo,
		logradouro_google, tipo_ponto_servico
	)
	WITH ip_proximo AS (
		SELECT DISTINCT o.id_ponto_servico, (
			SELECT ponto_servico_key
			FROM
			dw.haversine_ponto_ip(o.latitude_ocorrencia::numeric, o.longitude_ocorrencia::numeric)
		)
		FROM staging.view_ocorrencias o
		WHERE o.id_ponto_servico IS NOT NULL
		AND o.tipo_ponto_servico <> 'Ponto IP'
		AND NOT EXISTS (
			SELECT 1
			FROM dw.dim_ponto_servico p
			WHERE p.id_ponto_servico = o.id_ponto_servico
		)
	)
	SELECT
	i.id_ponto_servico,
	p.endereco,
	o.latitude_ocorrencia latitude,
	o.longitude_ocorrencia longitude,
	p.cidade,
	p.bairro,
	p.logradouro_eixo,
	p.logradouro_google,
	o.tipo_ponto_servico
	FROM ip_proximo i
	LEFT JOIN dw.dim_ponto_servico p ON p.ponto_servico_key = i.ponto_servico_key
	LEFT JOIN staging.ocorrencias o ON o.id_ponto_servico = i.id_ponto_servico
	ON CONFLICT (id_ponto_servico) DO NOTHING;

	MERGE INTO dw.accfact_ocorrencias_ip t
	USING (
		SELECT
			COALESCE(d_r.data_reclamacao_key, -1) data_reclamacao_key,
			COALESCE(d_au.data_autorizacao_key, -1) data_autorizacao_key,
			COALESCE(d_at.data_atendimento_key, -1) data_atendimento_key,
			COALESCE(d_t.data_turno_equipe_key, -1) data_turno_equipe_key,
			s.datahora_reclamacao,
			s.datahora_autorizacao_ocorrencia,
			s.datahora_ordem_servico,
			s.datahora_limite_atendimento,
			s.datahora_inicio_atendimento,
			s.datahora_conclusao_atendimento,
			s.datahora_atendimento,
			COALESCE(p.ponto_servico_key, -1) ponto_servico_key,
			COALESCE(s_ip.solicitante_key, -1) solicitante_key,
			COALESCE(smsa.status_motivo_solucao_key, -1) status_motivo_solucao_key,
			COALESCE(toso.tipo_origem_status_key, -1) tipo_origem_status_key,
			COALESCE(e.equipe_key, -1) equipe_key,
			s.id_ocorrencia,
			s.id_ordem_servico,
			s.index_orderm_servico,
			s.id_atendimento,
			s.id_reprogramacao,
			s.protocolo_solicitacao,
			s.contagem_solicitacao,
			CASE
				WHEN datahora_atendimento IS NOT NULL THEN 1
				ELSE 0
			END contagem_atendimento,
			EXTRACT(EPOCH FROM (datahora_autorizacao_ocorrencia - datahora_reclamacao)) / 60.0 tempo_para_autorizacao_minutos,
			EXTRACT(EPOCH FROM (datahora_atendimento - datahora_reclamacao)) / 60.0 tempo_para_atendimento_minutos,
			EXTRACT(EPOCH FROM (datahora_conclusao_atendimento - datahora_inicio_atendimento)) / 60.0 duracao_atendimento_equipe_minutos
		FROM staging.ocorrencias s
		LEFT JOIN dw.dim_data_reclamacao d_r
		ON COALESCE(TO_CHAR(s.datahora_reclamacao, 'YYYYMMDD')::int, -1) = d_r.data_reclamacao_key
		LEFT JOIN dw.dim_data_autorizacao d_au
		ON COALESCE(TO_CHAR(s.datahora_autorizacao_ocorrencia, 'YYYYMMDD')::int, -1) = d_au.data_autorizacao_key
		LEFT JOIN dw.dim_data_atendimento d_at
		ON COALESCE(TO_CHAR(s.datahora_atendimento, 'YYYYMMDD')::int, -1) = d_at.data_atendimento_key
		LEFT JOIN dw.dim_data_turno_equipe d_t
		ON COALESCE(TO_CHAR(s.datahora_atendimento - INTERVAL '4 hour', 'YYYYMMDD')::int, -1) = d_t.data_turno_equipe_key
		LEFT JOIN dw.dim_ponto_servico p ON p.id_ponto_servico = 
			COALESCE(s.id_ponto_servico,
				(SELECT id_ponto_servico FROM dw.haversine_ponto_ip(s.latitude_ocorrencia::numeric, s.longitude_ocorrencia::numeric))
			)
		LEFT JOIN dw.dim_solicitante_ip s_ip ON s_ip.hash_solicitante = s.hash_reclamante
		LEFT JOIN dw.dim_status_motivo_solucao_atendimento smsa ON
		smsa.descricao_status_atendimento = s.descricao_status_atendimento AND
		smsa.descricao_motivo_atendimento = s.descricao_motivo_atendimento AND
		smsa.descricao_solucao_atendimento = s.descricao_solucao_atendimento AND
		smsa.descricao_prazo_atendimento = s.descricao_prazo_atendimento
		LEFT JOIN dw.dim_tipo_origem_status_ocorrencia toso ON
		toso.descricao_tipo_ocorrencia = s.descricao_tipo_ocorrencia AND
		toso.descricao_origem_ocorrencia = s.descricao_origem_ocorrencia AND
		toso.descricao_status_ocorrencia = s.descricao_status_ocorrencia AND
		toso.sigla_prioridade_ocorrencia = s.sigla_prioridade_ocorrencia AND
		toso.descricao_prioridade_ocorrencia = s.descricao_prioridade_ocorrencia
		LEFT JOIN dw.equipe_manutencao e ON e.descricao_equipe = s.descricao_equipe
	) AS s
	ON s.data_reclamacao_key = t.data_reclamacao_key AND s.id_ocorrencia = t.id_ocorrencia
	WHEN MATCHED AND (
		s.datahora_autorizacao_ocorrencia IS DISTINCT FROM t.datahora_autorizacao_ocorrencia OR
		s.datahora_ordem_servico IS DISTINCT FROM t.datahora_ordem_servico OR
		s.datahora_limite_atendimento IS DISTINCT FROM t.datahora_limite_atendimento OR
		s.datahora_inicio_atendimento IS DISTINCT FROM t.datahora_inicio_atendimento OR
		s.datahora_conclusao_atendimento IS DISTINCT FROM t.datahora_conclusao_atendimento OR
		s.datahora_atendimento IS DISTINCT FROM t.datahora_atendimento OR
		s.ponto_servico_key IS DISTINCT FROM t.ponto_servico_key OR
		s.solicitante_key IS DISTINCT FROM t.solicitante_key OR
		s.status_motivo_solucao_key IS DISTINCT FROM t.status_motivo_solucao_key OR
		s.tipo_origem_status_key IS DISTINCT FROM t.tipo_origem_status_key OR
		s.equipe_key IS DISTINCT FROM t.equipe_key OR
		s.id_ordem_servico IS DISTINCT FROM t.id_ordem_servico OR
		s.id_atendimento IS DISTINCT FROM t.id_atendimento OR
		s.id_reprogramacao IS DISTINCT FROM t.id_reprogramacao
	)
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func MergeAccFactTicketIot(dbpool *pgxpool.Pool) {
	query := `MERGE INTO dw.accfact_tickets_iot t
	USING (
		SELECT s.id_ticket, s.status, s.tipo_ticket, s.datahora_criacao,
		s.datahora_iniciado, s.datahora_cancelado, s.datahora_conclusao,
		COALESCE(d1.lcu_key, -1) lcu_key,
		COALESCE(d2.data_criacao_key, -1) data_criacao_key,
		COALESCE(d3.data_iniciado_key, -1) data_iniciado_key,
		COALESCE(d4.data_cancelado_key, -1) data_cancelado_key,
		COALESCE(d5.data_conclusao_key, -1) data_conclusao_key,
		COALESCE(p.ponto_servico_key, -1) ponto_servico_key

		FROM staging.tickets_iot s

		LEFT JOIN dw.dim_lcu d1 ON s.deveui = d1.deveui
		AND d1.indicador_linha_valida = 'Corrente'

		LEFT JOIN dw.dim_data_criacao d2
		ON COALESCE(TO_CHAR(s.datahora_criacao, 'YYYYMMDD')::int, -1) = d2.data_criacao_key

		LEFT JOIN dw.dim_data_iniciado d3
		ON COALESCE(TO_CHAR(s.datahora_iniciado, 'YYYYMMDD')::int, -1) = d3.data_iniciado_key

		LEFT JOIN dw.dim_data_cancelado d4
		ON COALESCE(TO_CHAR(s.datahora_cancelado, 'YYYYMMDD')::int, -1) = d4.data_cancelado_key

		LEFT JOIN dw.dim_data_conclusao d5
		ON COALESCE(TO_CHAR(s.datahora_conclusao, 'YYYYMMDD')::int, -1) = d5.data_conclusao_key

		LEFT JOIN dw.dim_ponto_servico p ON p.id_ponto_servico = d1.id_exati_lcu
		
	) AS s
	ON s.id_ticket = t.id_ticket
	WHEN MATCHED AND s.status IS DISTINCT FROM t.status_ticket THEN
	UPDATE SET
	status_ticket = COALESCE(s.status, t.status_ticket),
	data_criacao_key = COALESCE(s.data_criacao_key, t.data_criacao_key),
	data_iniciado_key = COALESCE(s.data_iniciado_key, t.data_iniciado_key),
	data_cancelado_key = COALESCE(s.data_cancelado_key, t.data_cancelado_key),
	data_conclusao_key = COALESCE(s.data_conclusao_key, t.data_conclusao_key),
	lcu_key = COALESCE(s.lcu_key, t.lcu_key),
	datahora_criacao = COALESCE(s.datahora_criacao, t.datahora_criacao),
	datahora_iniciado = COALESCE(s.datahora_iniciado, t.datahora_iniciado),
	datahora_cancelado = COALESCE(s.datahora_cancelado, t.datahora_cancelado),
	datahora_conclusao = COALESCE(s.datahora_conclusao, t.datahora_conclusao),
	tipo_ticket = COALESCE(s.tipo_ticket, t.tipo_ticket),
	ponto_servico_key = COALESCE(s.ponto_servico_key, t.ponto_servico_key),
	tempo_conclusao_minutos = EXTRACT(EPOCH FROM (s.datahora_conclusao - s.datahora_criacao))::int / 60

	WHEN NOT MATCHED THEN
	INSERT (
		id_ticket, data_criacao_key, data_iniciado_key, data_cancelado_key,
		data_conclusao_key, lcu_key, datahora_criacao, datahora_iniciado,
		datahora_cancelado, datahora_conclusao, status_ticket, tipo_ticket,
		ponto_servico_key, tempo_conclusao_minutos
	) VALUES (
		s.id_ticket, s.data_criacao_key, s.data_iniciado_key, s.data_cancelado_key,
		s.data_conclusao_key, s.lcu_key, s.datahora_criacao, s.datahora_iniciado,
		s.datahora_cancelado, s.datahora_conclusao, s.status, s.tipo_ticket,
		s.ponto_servico_key, EXTRACT(EPOCH FROM (s.datahora_conclusao - s.datahora_criacao))::int / 60
	);

	TRUNCATE TABLE staging.tickets_iot;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
