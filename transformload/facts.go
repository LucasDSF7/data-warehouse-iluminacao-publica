package transformload

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InsertFatoComunicacoesIot(dbpool *pgxpool.Pool) {
	query := `INSERT INTO dw.fato_comunicacoes_iot (
		data_key, lcu_key, ponto_servico_key, datahora_comunicacao,
		tensao, luminancia, nivel_dimerizacao, corrente, potencia,
		fator_potencia, energia_consumida, rssi, snr
	)
	SELECT
		COALESCE(dimdata.data_key, -1),
		COALESCE(dimlcu.lcu_key, -1),
		COALESCE(dimponto_servico.ponto_servico_key, -1),
		s.datahora_comunicacao,
		s.tensao,
		s.luminancia,
		s.nivel_dimerizacao,
		s.corrente,
		s.potencia,
		s.fator_potencia,
		s.energia_consumida,
		s.rssi,
		s.snr
	FROM staging.comunicacoes_iot s

	LEFT JOIN dw.dim_data dimdata
	ON TO_CHAR(s.datahora_comunicacao::date, 'YYYYMMDD')::integer = dimdata.data_key

	LEFT JOIN dw.dim_lcu dimlcu
	ON s.deveui = dimlcu.deveui AND dimlcu.indicador_linha_valida = 'Corrente'

	LEFT JOIN dw.dim_ponto_servico dimponto_servico
	ON s.id_exati_lcu = dimponto_servico.id_ponto_servico

	ON CONFLICT(lcu_key, datahora_comunicacao) DO NOTHING;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func MergeMaterialAplicado(dbpool *pgxpool.Pool) {
	query := `
	MERGE INTO dw.fato_material_aplicado f
	USING (
	SELECT
		COALESCE(d.data_key, -1) data_key,
		COALESCE(e.equipe_key, -1) equipe_key,
		COALESCE(m.material_key, -1) material_key,
		COALESCE(accf.ponto_servico_key, p.ponto_servico_key, -1) ponto_servico_key,
		s.datahora_inicio_aplicacao_material,
		s.datahora_conclusao_aplicacao_material,
		COALESCE(s.datahora_conclusao_aplicacao_material, s.datahora_inicio_aplicacao_material) datahora_aplicacao_material,
		s.id_ocorrencia_aplicacao,
		s.id_atendimento_aplicacao,
		SUM(s.quantidade_aplicado_material) quantidade_aplicado_material,
		(SUM(s.valor_total_material_linha) / NULLIF(SUM(s.quantidade_aplicado_material), 0)) valor_unitario_material,
		SUM(s.valor_total_material_linha) valor_total_material_linha
	FROM staging.material_aplicado s
	LEFT JOIN dw.dim_data d ON d.data_key = TO_CHAR(s.datahora_inicio_aplicacao_material::date, 'YYYYMMDD')::int
	LEFT JOIN dw.dim_equipe_manutencao e ON e.descricao_equipe = s.descricao_equipe
	LEFT JOIN dw.dim_materiais_ip m ON m.id_material = s.id_material
	LEFT JOIN dw.accfact_ocorrencias_ip accf ON accf.id_atendimento = s.id_atendimento_aplicacao -- Prioridade para declarar ponto_servico_key
	LEFT JOIN dw.dim_ponto_servico p ON p.id_ponto_servico = s.id_ponto_servico
	GROUP BY 
		COALESCE(d.data_key, -1),
		COALESCE(e.equipe_key, -1) ,
		COALESCE(m.material_key, -1) ,
		COALESCE(accf.ponto_servico_key, p.ponto_servico_key, -1),
		s.datahora_inicio_aplicacao_material,
		s.datahora_conclusao_aplicacao_material,
		COALESCE(s.datahora_conclusao_aplicacao_material, s.datahora_inicio_aplicacao_material),
		s.id_ocorrencia_aplicacao,
		s.id_atendimento_aplicacao
	) s
	ON s.material_key = f.material_key AND s.id_atendimento_aplicacao = f.id_atendimento_aplicacao
	WHEN MATCHED AND (
		f.datahora_aplicacao_material IS DISTINCT FROM s.datahora_aplicacao_material OR
		f.equipe_key IS DISTINCT FROM s.equipe_key OR
		f.quantidade_aplicado_material IS DISTINCT FROM s.quantidade_aplicado_material
	) THEN
	UPDATE SET
		data_key = COALESCE(s.data_key, f.data_key),
		equipe_key = COALESCE(s.equipe_key, f.equipe_key),
		ponto_servico_key = COALESCE(s.ponto_servico_key, f.ponto_servico_key),
		datahora_inicio_aplicacao_material = COALESCE(s.datahora_inicio_aplicacao_material, f.datahora_inicio_aplicacao_material),
		datahora_conclusao_aplicacao_material = COALESCE(s.datahora_conclusao_aplicacao_material, f.datahora_conclusao_aplicacao_material),
		datahora_aplicacao_material = COALESCE(s.datahora_aplicacao_material, f.datahora_aplicacao_material),
		quantidade_aplicado_material = COALESCE(s.quantidade_aplicado_material, f.quantidade_aplicado_material),
		valor_total_material_linha = COALESCE(s.quantidade_aplicado_material, f.quantidade_aplicado_material) * f.valor_unitario_material
	WHEN NOT MATCHED THEN
	INSERT (
		data_key, equipe_key, material_key, ponto_servico_key,
		datahora_inicio_aplicacao_material, datahora_conclusao_aplicacao_material,
		datahora_aplicacao_material, id_ocorrencia_aplicacao, id_atendimento_aplicacao,
		quantidade_aplicado_material, valor_unitario_material, valor_total_material_linha
	)
	VALUES (
		s.data_key, s.equipe_key, s.material_key, s.ponto_servico_key,
		s.datahora_inicio_aplicacao_material, s.datahora_conclusao_aplicacao_material,
		s.datahora_aplicacao_material, s.id_ocorrencia_aplicacao, s.id_atendimento_aplicacao,
		s.quantidade_aplicado_material, s.valor_unitario_material, s.valor_total_material_linha
	);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
