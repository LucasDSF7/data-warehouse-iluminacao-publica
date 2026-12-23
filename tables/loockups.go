package tables

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func DimEquipeManutencaoLookUp(dbpool *pgxpool.Pool) {
	query := `
	CREATE TABLE IF NOT EXISTS lookup.dim_equipe_manutencao (
		descricao_equipe VARCHAR(30),
		tipo_equipe VARCHAR(40)
	);

	COMMENT ON TABLE lookup.dim_equipe_manutencao IS 'Registros manuais para adicionar atributos na dimensão de equipes de manutenção.';
	COMMENT ON COLUMN lookup.dim_equipe_manutencao.tipo_equipe IS 'Tipo de equipe de manutenção. Pode ser "Equipe de manutenção", "Equipe de Validação", "Equipe CCO"';
	CREATE UNIQUE INDEX uq_lup_equipe_manuntencao ON lookup.dim_equipe_manutencao (descricao_equipe);

	INSERT INTO lookup.dim_equipe_manutencao (
		descricao_equipe,
		tipo_equipe
	)
	SELECT descricao_equipe,
		CASE
			WHEN descricao_equipe ILIKE 'RAAG%' THEN 'Equipe de manutenção'
			WHEN descricao_equipe ILIKE '%Valida%' THEN 'Equipe de validação'
			WHEN descricao_equipe ILIKE 'Equipe%' THEN 'Equipe de manutenção'
			WHEN descricao_equipe = 'CCO' THEN 'Equipe CCO'
			WHEN descricao_equipe ILIKE 'Ronda%' THEN 'Ronda'
			ELSE 'Indeterminado'
		END tipo_equipe
	FROM dw.dim_equipe_manutencao
	ON CONFLICT (descricao_equipe) DO NOTHING;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func DimTipoOrigemStatusOcorrenciaLookup(dbpool *pgxpool.Pool) {
	query := `
	CREATE TABLE IF NOT EXISTS lookup.dim_tipo_origem_status_ocorrencia (
		descricao_origem_ocorrencia VARCHAR(50),
		descricao_origem_reclamacao VARCHAR(50)
	);

	INSERT INTO lookup.dim_tipo_origem_status_ocorrencia (
		descricao_origem_ocorrencia, descricao_origem_reclamacao
	)
	VALUES
		('App', 'Munícipe'),
		('Bright City', 'Telegestão'),
		('Call Center', 'Munícipe'),
		('Chatbot', 'Munícipe'),
		('Internet', 'Munícipe'),
		('Prefeitura', 'Prefeitura'),
		('Ronda própria', 'Ronda');
	
	ALTER TABLE lookup.dim_tipo_origem_status_ocorrencia ADD COLUMN descricao_tipo_ocorrencia VARCHAR(100);
	ALTER TABLE lookup.dim_tipo_origem_status_ocorrencia ADD COLUMN descricao_tipo_solicitacao VARCHAR(40);

	INSERT INTO lookup.dim_tipo_origem_status_ocorrencia (
		descricao_tipo_ocorrencia, descricao_tipo_solicitacao
	)
	VALUES
		('Lâmp. acesa - Sensor com Defeito', 'Corretiva IPAD e IPAN'),
		('Lâmp. acesa durante dia 16mts', 'Corretiva IPAD e IPAN'),
		('Lâmp. acesa durante dia', 'Corretiva IPAD e IPAN'),
		('Lâmp. Acende e Apaga 16mts', 'Corretiva IPAD e IPAN'),
		('Falha no Driver', 'Corretiva IPAD e IPAN'),
		('Lâmp. apagada 16mts', 'Corretiva IPAD e IPAN'),
		('Baixo Fator de Potência', 'Corretiva IPAD e IPAN'),
		('Lâmp. apagada', 'Corretiva IPAD e IPAN'),
		('Lâmp. oscilando', 'Corretiva IPAD e IPAN'),
		('Lâmp. Acende e Apaga', 'Corretiva IPAD e IPAN'),
		('LCU sem comunicação', 'Corretiva IPAD e IPAN'),
		('Lâmp. apagada - Interferência Luminosa', 'Corretiva IPAD e IPAN')
		('Falha na LCU', 'Corretiva IPAD e IPAN');

	ALTER TABLE lookup.dim_tipo_origem_status_ocorrencia ADD COLUMN descricao_tipo_ocorrencia_bright VARCHAR(150) DEFAULT 'Não se aplica';
	
	UPDATE lookup.dim_tipo_origem_status_ocorrencia
	SET descricao_tipo_ocorrencia_bright = 'Sem Comunicação'
	WHERE descricao_tipo_ocorrencia = 'LCU sem comunicação';

	UPDATE lookup.dim_tipo_origem_status_ocorrencia
	SET descricao_tipo_ocorrencia_bright = 'Falha na LCU'
	WHERE descricao_tipo_ocorrencia = 'Falha na LCU';

	UPDATE lookup.dim_tipo_origem_status_ocorrencia
	SET descricao_tipo_ocorrencia_bright = 'Lâmp. Apagada - Interferência Luminosa'
	WHERE descricao_tipo_ocorrencia = 'Lâmp. apagada - Interferência Luminosa';

	UPDATE lookup.dim_tipo_origem_status_ocorrencia
	SET descricao_tipo_ocorrencia_bright = 'Lâmp. Acesa Durante o Dia - Sensor com defeito'
	WHERE descricao_tipo_ocorrencia = 'Lâmp. acesa - Sensor com Defeito';

	UPDATE lookup.dim_tipo_origem_status_ocorrencia
	SET descricao_tipo_ocorrencia_bright = 'Falha no Driver'
	WHERE descricao_tipo_ocorrencia = 'Falha no Driver';
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func QuartilTensaoLcu(dbpool *pgxpool.Pool) {
	query := `
	CREATE TABLE IF NOT EXISTS lookup.quartil_tensao_lcu (
		lcu_key BIGINT PRIMARY KEY,
		tensao_minima decimal(6,2),
		q1 decimal(6,2),
		mediana decimal(6,2),
		q3 decimal(6,2),
		tensao_maxima decimal(6,2),
		extremo_minimo decimal(6,2),
		extremo_maximo decimal(6,2),
		data_modificacao_linha date
	);
	CREATE UNIQUE INDEX uq_quartil_tensao ON lookup.quartil_tensao_lcu (lcu_key);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
