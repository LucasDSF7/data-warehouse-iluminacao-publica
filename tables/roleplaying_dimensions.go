package tables

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RolePlayDataAutorizacao(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW dw.dim_data_autorizacao AS
	SELECT
	data_key AS data_autorizacao_key,
	data AS data_autorizacao, dia_no_mes AS dia_no_mes_autorizacao,
	dia_no_ano AS dia_no_ano_autorizacao,
	nome_dia_semana AS nome_dia_semana_autorizacao,
	semana_do_ano AS semana_do_ano_autorizacao,
	numero_mes AS numero_mes_autorizacao,
	nome_mes AS nome_mes_autorizacao, ano AS ano_autorizacao,
	trimestre AS trimestre_autorizacao,
	trimestre_ano AS trimestre_ano_autorizacao,
	trimestre_contrato_aracaju AS trimestre_contrato_aracaju_autorizacao
	FROM dw.dim_data;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func RolePlayDataAtendimento(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW dw.dim_data_atendimento AS
	SELECT
	data_key AS data_atendimento_key, data AS data_atendimento,
	dia_no_mes AS dia_no_mes_atendimento,
	dia_no_ano AS dia_no_ano_atendimento,
	nome_dia_semana AS nome_dia_semana_atendimento,
	semana_do_ano AS semana_do_ano_atendimento,
	numero_mes AS numero_mes_atendimento,
	nome_mes AS nome_mes_atendimento, ano AS ano_atendimento,
	trimestre AS trimestre_atendimento,
	trimestre_ano AS trimestre_ano_atendimento,
	trimestre_contrato_aracaju AS trimestre_contrato_aracaju_atendimento
	FROM dw.dim_data;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func RolePlayDataCriacao(dbpool *pgxpool.Pool) {
	query := `CREATE OR REPLACE VIEW dw.dim_data_criacao AS
	SELECT
		data_key AS data_criacao_key,
		data AS data_criacao,
		dia_no_mes AS dia_no_mes_criacao,
		dia_no_ano AS dia_no_ano_criacao,
		nome_dia_semana AS nome_dia_semana_criacao,
		semana_do_ano AS semana_do_ano_criacao,
		numero_mes AS numero_mes_criacao,
		nome_mes AS nome_mes_criacao,
		ano AS ano_criacao,
		trimestre AS trimestre_criacao,
		trimestre_ano AS trimestre_ano_criacao,
		trimestre_contrato_aracaju AS trimestre_contrato_aracaju_criacao
	FROM dw.dim_data
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func RolePlayDataIniciado(dbpool *pgxpool.Pool) {
	query := `CREATE OR REPLACE VIEW dw.dim_data_iniciado AS
	SELECT
		data_key AS data_iniciado_key,
		data AS data_iniciado,
		dia_no_mes AS dia_no_mes_iniciado,
		dia_no_ano AS dia_no_ano_iniciado,
		nome_dia_semana AS nome_dia_semana_iniciado,
		semana_do_ano AS semana_do_ano_iniciado,
		numero_mes AS numero_mes_iniciado,
		nome_mes AS nome_mes_iniciado,
		ano AS ano_iniciado,
		trimestre AS trimestre_iniciado,
		trimestre_ano AS trimestre_ano_iniciado,
		trimestre_contrato_aracaju AS trimestre_contrato_aracaju_iniciado
	FROM dw.dim_data
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func RolePlayDataCancelado(dbpool *pgxpool.Pool) {
	query := `CREATE OR REPLACE VIEW dw.dim_data_cancelado AS
	SELECT
		data_key AS data_cancelado_key,
		data AS data_cancelado,
		dia_no_mes AS dia_no_mes_cancelado,
		dia_no_ano AS dia_no_ano_cancelado,
		nome_dia_semana AS nome_dia_semana_cancelado,
		semana_do_ano AS semana_do_ano_cancelado,
		numero_mes AS numero_mes_cancelado,
		nome_mes AS nome_mes_cancelado,
		ano AS ano_cancelado,
		trimestre AS trimestre_cancelado,
		trimestre_ano AS trimestre_ano_cancelado,
		trimestre_contrato_aracaju AS trimestre_contrato_aracaju_cancelado
	FROM dw.dim_data
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func RolePlayDataConclusao(dbpool *pgxpool.Pool) {
	query := `CREATE OR REPLACE VIEW dw.dim_data_conclusao AS
	SELECT
		data_key AS data_conclusao_key,
		data AS data_conclusao,
		dia_no_mes AS dia_no_mes_conclusao,
		dia_no_ano AS dia_no_ano_conclusao,
		nome_dia_semana AS nome_dia_semana_conclusao,
		semana_do_ano AS semana_do_ano_conclusao,
		numero_mes AS numero_mes_conclusao,
		nome_mes AS nome_mes_conclusao,
		ano AS ano_conclusao,
		trimestre AS trimestre_conclusao,
		trimestre_ano AS trimestre_ano_conclusao,
		trimestre_contrato_aracaju AS trimestre_contrato_aracaju_conclusao
	FROM dw.dim_data
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func RolePlayDataReclamacao(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW dw.dim_data_reclamacao AS
	SELECT
	data_key AS data_reclamacao_key, data AS data_reclamacao,
	dia_no_mes AS dia_no_mes_reclamacao,
	dia_no_ano AS dia_no_ano_reclamacao,
	nome_dia_semana AS nome_dia_semana_reclamacao,
	semana_do_ano AS semana_do_ano_reclamacao,
	numero_mes AS numero_mes_reclamacao,
	nome_mes AS nome_mes_reclamacao, ano AS ano_reclamacao,
	trimestre AS trimestre_reclamacao,
	trimestre_ano AS trimestre_ano_reclamacao,
	trimestre_contrato_aracaju AS trimestre_contrato_aracaju_reclamacao
	FROM dw.dim_data;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func RolePlayDataTurnoEquipe(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW dw.dim_data_turno_equipe AS
	SELECT
	data_key AS data_turno_equipe_key, data AS data_turno_equipe,
	dia_no_mes AS dia_no_mes_turno_equipe,
	dia_no_ano AS dia_no_ano_turno_equipe,
	nome_dia_semana AS nome_dia_semana_turno_equipe,
	semana_do_ano AS semana_do_ano_turno_equipe,
	numero_mes AS numero_mes_turno_equipe,
	nome_mes AS nome_mes_turno_equipe,
	ano AS ano_turno_equipe, trimestre AS trimestre_turno_equipe,
	trimestre_ano AS trimestre_ano_turno_equipe,
	trimestre_contrato_aracaju AS trimestre_contrato_aracaju_turno_equipe
	FROM dw.dim_data;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
