package tables

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func StagingComunicacoesIot(dbpool *pgxpool.Pool) {
	query := `CREATE TABLE IF NOT EXISTS staging.comunicacoes_iot (
		id_lcu VARCHAR(50),
		codigo_barras VARCHAR(30),
		deveui VARCHAR(50),
		nome_lcu VARCHAR(50),
		id_exati_lcu INT,
		datahora_cadastro timestamp,
		latitude_lcu FLOAT,
		longitude_lcu FLOAT,
		id_grupo_ip VARCHAR(40),
		nome_grupo_ip VARCHAR(40),
		datahora_comunicacao timestamp,
		datahora_linha timestamp,
		tensao DECIMAL(5,2),
		luminancia DECIMAL(8,2),
		nivel_dimerizacao SMALLINT,
		corrente DECIMAL(5,2),
		potencia DECIMAL(5,2),
		fator_potencia DECIMAL(3,2),
		energia_consumida DECIMAL(11,2),
		rssi SMALLINT,
		snr DECIMAL (4,1)
	)
	
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func StagingMaterialAplicado(dbpool *pgxpool.Pool) {
	query := `
	CREATE TABLE IF NOT EXISTS staging.material_aplicado (
		descricao_equipe text,
		id_material smallint,
		id_ponto_servico int,
		datahora_inicio_aplicacao_material TIMESTAMP,
		datahora_conclusao_aplicacao_material TIMESTAMP,
		id_ocorrencia_aplicacao INT, -- Degenerate dimension
		id_atendimento_aplicacao INT, -- Degenerate dimension
		quantidade_aplicado_material INT,
		valor_total_material_linha DECIMAL (15,2)
	);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

// Granularidade dos timestamps do sistema operacional é minutos.
// staging.ocorrencias_prazo é utilizado para identificar
// quais atendimentos da Exati podem ser validados para a
// contagem de prazo de atendimento.
func StagingOcorrencias(dbpool *pgxpool.Pool) {
	query := `CREATE TABLE IF NOT EXISTS staging.ocorrencias (
		id_ponto_servico INT,
		id_ponto_servico_atendido INT,
		datahora_reclamacao TIMESTAMP,
		datahora_limite_atendimento TIMESTAMP,
		datahora_inicio_atendimento TIMESTAMP,
		datahora_autorizacao_ocorrencia TIMESTAMP,
		datahora_ordem_servico TIMESTAMP,
		datahora_conclusao_atendimento TIMESTAMP,
		datahora_atendimento TIMESTAMP,
		nome_reclamante VARCHAR(50),
		hash_reclamante TEXT,
		descricao_status_atendimento VARCHAR(30),
		descricao_motivo_atendimento VARCHAR(50),
		descricao_solucao_atendimento VARCHAR(20),
		descricao_tipo_ocorrencia VARCHAR(50),
		descricao_equipe VARCHAR(40),
		id_status_ocorrencia SMALLINT,
		descricao_status_ocorrencia VARCHAR(30),
		descricao_origem_ocorrencia VARCHAR(30),
		id_ordem_servico INT,
		index_ordem_servico SMALLINT,
		id_atendimento INT,
		latitude_ocorrencia FLOAT,
		longitude_ocorrencia FLOAT,
		id_ocorrencia INT,
		index_ocorrencia SMALLINT,
		protocolo_solicitacao TEXT,
		contagem_solicitacao SMALLINT,
		contagem_atendimento SMALLINT,
		sigla_prioridade_ocorrencia VARCHAR(10),
		descricao_prioridade_ocorrencia VARCHAR(30),
		id_reprogramacao_atual INT,
		tipo_ponto_servico VARCHAR(30),
		atendimento_avulso INT,
		atendimento_android INT
	);

	CREATE TABLE IF NOT EXISTS staging.ocorrencias_prazo (
		id_atendimento INT,
		descricao_prazo VARCHAR(30),
		indicador_avulso INT
	);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
	StagingViewOcorrencias(dbpool)
}

// Granularidade dos timestamps do sistema operacional é minutos.
func StagingImpossibilidades(dbpool *pgxpool.Pool) {
	query := `CREATE TABLE IF NOT EXISTS staging.impossibilidades (
		id_ponto_servico INT,
		datahora_reclamacao TIMESTAMP,
		datahora_limite_atendimento TIMESTAMP,
		datahora_inicio_atendimento TIMESTAMP,
		datahora_autorizacao_ocorrencia TIMESTAMP,
		datahora_ordem_servico TIMESTAMP,
		datahora_conclusao_atendimento TIMESTAMP,
		nome_reclamante VARCHAR(50),
		hash_reclamante TEXT,
		descricao_status_atendimento VARCHAR(30),
		descricao_motivo_atendimento VARCHAR(50),
		descricao_solucao_atendimento VARCHAR(20),
		descricao_tipo_ocorrencia VARCHAR(50),
		descricao_equipe VARCHAR(40),
		id_status_ocorrencia SMALLINT,
		descricao_status_ocorrencia VARCHAR(30),
		descricao_origem_ocorrencia VARCHAR(30),
		id_ordem_servico INT,
		index_ordem_servico SMALLINT,
		id_atendimento INT,
		latitude_ocorrencia FLOAT,
		longitude_ocorrencia FLOAT,
		id_ocorrencia INT,
		index_ocorrencia SMALLINT,
		protocolo_solicitacao TEXT,
		contagem_solicitacao SMALLINT,
		contagem_atendimento SMALLINT,
		sigla_prioridade_ocorrencia VARCHAR(10),
		descricao_prioridade_ocorrencia VARCHAR(30),
		id_reprogramacao_atual INT,
		tipo_ponto_servico VARCHAR(30),
		atendimento_relacionado TEXT
	);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func StagingMateriaisIp(dbpool *pgxpool.Pool) {
	query := `
	CREATE TABLE IF NOT EXISTS staging.materiais_ip (
		id_material smallint,
		codigo_material text,
		codigo_auxiliar_material text,
		descricao_material text,
		id_unidade_mediacao_material smallint,
		sigla_unidade_medicao_material text,
		descricao_unidade_medicao_material text,
		id_familia_material smallint,
		codigo_familia_material text,
		descricao_familia_material text,
		id_tipo_material smallint,
		sigla_tipo_material text,
		descricao_tipo_material text
	);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func StagingSolicitacoesIp(dbpool *pgxpool.Pool) {
	query := `
	CREATE TABLE IF NOT EXISTS staging.solicitacoes_ip (
		id_solicitacao INT,
		descricao_status_solicitacao VARCHAR(30),
		descricao_origem_solicitacao VARCHAR(30),
		id_ocorrencia INT
	);

	CREATE INDEX IF NOT EXISTS idx_ocorrencia_solicitacao ON staging.solicitacoes_ip (id_ocorrencia);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func StagingTicketsIot(dbpool *pgxpool.Pool) {
	query := `CREATE TABLE IF NOT EXISTS staging.tickets_iot (
		id_ticket VARCHAR(30),
		deveui VARCHAR(20),
		status VARCHAR(20),
		tipo_ticket VARCHAR(50),
		datahora_criacao TIMESTAMP,
		datahora_iniciado TIMESTAMP,
		datahora_cancelado TIMESTAMP,
		datahora_conclusao TIMESTAMP
	);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
