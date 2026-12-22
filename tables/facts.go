package tables

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Transaction Fact Table.
// Uma linha para cada comunicação de cada dispositivo Iot.
// Possui as métricas da luminária LED em que a LCU está instalada.
func FatoComunicacoesIot(dbpool *pgxpool.Pool) {
	query := `CREATE TABLE IF NOT EXISTS dw.fato_comunicacoes_iot(
		data_key BIGINT REFERENCES dw.dim_data(data_key),
		lcu_key BIGINT REFERENCES dw.dim_lcu(lcu_key),
		ponto_servico_key BIGINT REFERENCES dw.dim_ponto_servico(ponto_servico_key),
		datahora_comunicacao TIMESTAMP,
		tensao DECIMAL(5,2),
		luminancia DECIMAL(8,2),
		nivel_dimerizacao SMALLINT,
		corrente DECIMAL(5,2),
		potencia DECIMAL(5,2),
		fator_potencia DECIMAL(3,2),
		energia_consumida DECIMAL(11,2),
		rssi SMALLINT,
		snr DECIMAL (4,1),
		CONSTRAINT uk_fato_lcu_tempo UNIQUE (lcu_key, datahora_comunicacao)
	);
	
	CREATE INDEX IF NOT EXISTS idx_fato_data ON dw.fato_comunicacoes_iot(data_key);
	CREATE INDEX IF NOT EXISTS idx_fato_lcu ON dw.fato_comunicacoes_iot(lcu_key);
	CREATE INDEX IF NOT EXISTS idx_fato_ponto_servico ON dw.fato_comunicacoes_iot(ponto_servico_key);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

// Accumulating Snapshot Fact Table.
// Possui colunas datahora com as principais milestones referentes a uma ocorrência
// de iluminação pública. Uma ocorrência é um chamado de manutenção feito por um solicitante.
// Possui dimensões role playing de data, dimensão
// de solicitentes, equipes e junk dimensions para flags de ocorrencia e atendimento.
// Os fatos são o tempo transcorrido entre milestones e contagem de solicitações e
// atendimento. O grão é uma linha por ocorrência de iluminação pública.
func FatoAccumulatingOcorrenciaIlumincacaoPublica(dbpool *pgxpool.Pool) {
	query := `CREATE TABLE IF NOT EXISTS dw.accfact_ocorrencias_ip(
		data_reclamacao_key INT,
		data_autorizacao_key INT,
		data_atendimento_key INT,
		data_turno_equipe_key INT,
		datahora_reclamacao TIMESTAMP,
		datahora_autorizacao_ocorrencia TIMESTAMP,
		datahora_ordem_servico TIMESTAMP,
		datahora_limite_atendimento TIMESTAMP,
		datahora_inicio_atendimento TIMESTAMP,
		datahora_conclusao_atendimento TIMESTAMP,
		datahora_atendimento TIMESTAMP,
		ponto_servico_key BIGINT,
		solicitante_key BIGINT,
		status_motivo_solucao_key BIGINT,
		tipo_origem_status_key BIGINT,
		reabertura_ocorrencia_key BIGINT,
		equipe_key BIGINT,
		id_ocorrencia INT, -- Degenerate Dimension
		id_ordem_servico INT, -- Degenerate Dimension
		index_ordem_servico SMALLINT, -- Degenerate Dimension
		id_atendimento INT, -- Degenerate Dimension
		protocolo_solicitacao TEXT, -- Degenerate Dimension
		contagem_solicitacao SMALLINT,
		contagem_atendimento SMALLINT,
		tempo_para_autorizacao_minutos NUMERIC,
		tempo_para_atendimento_minutos NUMERIC,
		duracao_atendimento_equipe_minutos NUMERIC
	);
	
	COMMENT ON TABLE dw.accfact_ocorrencias_ip IS 'Accumulating Snapshot Fact Table. 
	 Possui colunas datahora com as principais milestones referentes a uma ocorrência
	 de iluminação pública. Uma ocorrência é um chamado de manutenção feito por um solicitante.
	 Possui dimensões role playing de data, dimensão
	 de solicitentes, equipes e junk dimensions para flags de ocorrencia e atendimento.
	 Os fatos são o tempo transcorrido entre milestones e contagem de solicitações e
	 atendimento. O grão é uma linha por ocorrência de iluminação pública.';

	CREATE UNIQUE INDEX IF NOT EXISTS idx_accfact_id_ocorrencia_atendimento ON dw.accfact_ocorrencias_ip (id_ocorrencia, id_atendimento) WHERE id_atendimento IS NOT NULL;
	CREATE UNIQUE INDEX IF NOT EXISTS idx_accfact_id_ocorrencia_null ON dw.accfact_ocorrencias_ip (id_ocorrencia) WHERE id_atendimento IS NULL;
	`

	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

// Accumulating Snapshot Fact Table.
// Possui os principais milestones referentes a um Ticket de Telegestão.
// Um Ticket possui data de abertura, encaminhamento, conclusão e cancelamento.
// É um factless fact table, então será adicionada uma coluna para contagem.
// id_ticket é uma degenerate dimension.
func FatoTicketsTelegestao(dbpool *pgxpool.Pool) {
	query := `CREATE TABLE IF NOT EXISTS dw.accfact_tickets_iot(
		id_ticket VARCHAR(30),
		data_criacao_key INT,
		data_iniciado_key INT,
		data_cancelado_key INT,
		data_conclusao_key INT,
		lcu_key BIGINT REFERENCES dw.dim_lcu(lcu_key),
		ponto_servico_key BIGINT REFERENCES dw.dim_ponto_servico(ponto_servico_key),
		datahora_criacao TIMESTAMP,
		datahora_iniciado TIMESTAMP,
		datahora_cancelado TIMESTAMP,
		datahora_conclusao TIMESTAMP,
		status_ticket VARCHAR(20),
		tipo_ticket VARCHAR(50),
		tempo_conclusao_minutos INT,
		contagem_ticket INT DEFAULT 1
	);

	COMMENT ON TABLE dw.accfact_tickets_iot IS
		'Accumulating Snapshot Fact Table.
		Possui os principais milestones referentes a um Ticket de Telegestão.
		Um Ticket possui data de abertura, encaminhamento, conclusão e cancelamento.
		É um factless fact table, então será adicionada uma coluna para contagem.
		id_ticket é uma degenerate dimension.';
	COMMENT ON COLUMN dw.accfact_tickets_iot.id_ticket IS 'Degenerate dimension com id único de referência do ticket.';
	CREATE INDEX IF NOT EXISTS idx_accfact_id_ticket ON dw.accfact_tickets_iot (id_ticket);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func FatoMaterialAplicado(dbpool *pgxpool.Pool) {
	query := `
	CREATE TABLE IF NOT EXISTS dw.fato_material_aplicado (
		data_key INT,
		equipe_key BIGINT,
		material_key BIGINT,
		ponto_servico_key BIGINT,
		datahora_inicio_aplicacao_material TIMESTAMP,
		datahora_conclusao_aplicacao_material TIMESTAMP,
		datahora_aplicacao_material TIMESTAMP,
		id_ocorrencia_aplicacao INT, -- Degenerate dimension
		id_atendimento_aplicacao INT, -- Degenerate dimension
		quantidade_aplicado_material INT,
		valor_unitario_material DECIMAL (10,2),
		valor_total_material_linha DECIMAL (15,2)
	);

	CREATE INDEX IF NOT EXISTS idx_atendimento_material ON dw.fato_material_aplicado (id_atendimento_aplicacao);
	CREATE UNIQUE INDEX IF NOT EXISTS uq_idx_atendimento_material ON dw.fato_material_aplicado (material_key, id_atendimento_aplicacao);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func FatoPeriodicSnapshotLcuIot(dbpool *pgxpool.Pool) {
	query := `CREATE TABLE IF NOT EXISTS dw.periodicfact_lcu(
		data_key INT REFERENCES dw.dim_data(data_key), 
		lcu_key BIGINT REFERENCES dw.dim_lcu(lcu_key),
		ponto_servico_key BIGINT REFERENCES dw.dim_ponto_servico(ponto_servico_key),
		status VARCHAR(20)
	);
	COMMENT ON COLUMN dw.periodicfact_lcu.status IS 'Um valor entre On, Off, Pending ou Removida.';
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
