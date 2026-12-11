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
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
