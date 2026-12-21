package transformload

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func MergeQuartilTensaoLcu(dbpool *pgxpool.Pool) {
	var data_modificacao time.Time
	dbpool.QueryRow(context.Background(),
		`SELECT max(data_modificacao_linha) FROM lookup.quartil_tensao_lcu
	`).Scan(&data_modificacao)
	if data_modificacao.Day() == time.Now().Day() {
		fmt.Println("Não será atualizado a lookup.quartial_tensao_lcu")
		return
	}
	query := `
	MERGE INTO lookup.quartil_tensao_lcu q
	USING (
		SELECT
			lcu_key,
			min(tensao) tensao_minima,
			PERCENTILE_CONT(0.25) WITHIN GROUP (ORDER BY tensao) q1,
			PERCENTILE_CONT(0.50) WITHIN GROUP (ORDER BY tensao) mediana,
			PERCENTILE_CONT(0.75) WITHIN GROUP (ORDER BY tensao) q3,
			max(tensao) tensao_maxima
		FROM dw.fato_comunicacoes_iot
		WHERE tensao BETWEEN 80 AND 270
		AND datahora_comunicacao > datahora_comunicacao - '1 month'::interval
		GROUP BY lcu_key
	) AS s
	ON q.lcu_key = s.lcu_key
	AND s.mediana <> q.mediana
	WHEN MATCHED THEN
	UPDATE SET
	tensao_minima = s.tensao_minima,
	q1 = s.q1,
	mediana = s.mediana,
	q3 = s.q3,
	tensao_maxima = s.tensao_maxima,
	extremo_minimo = 
		CASE
			WHEN (s.q3 - s.q1) < 10 THEN s.q1 - 15
			ELSE s.q1 - 1.5 * (s.q3 - s.q1)
		END,
	extremo_maximo = 
		CASE
			WHEN (s.q3 - s.q1) < 10 THEN s.q3 + 15
			ELSE s.q3 + 1.5 * (s.q3 - s.q1)
		END,
	data_modificacao_linha = CURRENT_DATE
	WHEN NOT MATCHED THEN
	INSERT (
		lcu_key, tensao_minima, q1, mediana,
		q3, tensao_maxima, extremo_minimo,
		extremo_maximo, data_modificacao_linha
	)
	VALUES (
		s.lcu_key, s.tensao_minima, s.q1, s.mediana,
		s.q3, s.tensao_maxima,
		CASE
			WHEN (s.q3 - s.q1) < 10 THEN s.q1 - 15
			ELSE s.q1 - 1.5 * (s.q3 - s.q1)
		END,
		CASE
			WHEN (s.q3 - s.q1) < 10 THEN s.q3 + 15
			ELSE s.q3 + 1.5 * (s.q3 - s.q1)
		END,
		CURRENT_DATE
	);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
