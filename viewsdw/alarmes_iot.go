package viewsdw

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func AlertaComandoDesligado(dbpool *pgxpool.Pool) {
	UltimaComunicacaoIot(dbpool)
	query := `WITH horas_em_comunicar AS (
		SELECT ultima_comunicacao_iot.lcu_key,
		ultima_comunicacao_iot.ponto_servico_key,
		ultima_comunicacao_iot.datahora_comunicacao,
		CURRENT_TIMESTAMP::timestamp without time zone - ultima_comunicacao_iot.datahora_comunicacao AS interval_sem_comunicar
		FROM dw.ultima_comunicacao_iot
	), alarmes AS (
		SELECT ps.idcomando,
		date_trunc('second', min(u.interval_sem_comunicar)) AS interval_sem_comunicar,
		count(u.lcu_key) AS total_lcus,
		count(u.lcu_key) FILTER (WHERE u.interval_sem_comunicar > '04:00:00') AS quatro_horas_sem_comunicar,
		100 * count(u.lcu_key) FILTER (WHERE u.interval_sem_comunicar > '04:00:00') / NULLIF(count(u.lcu_key), 0) AS porcentagem_quatro_horas
		FROM horas_em_comunicar u
		JOIN dw.fato_comunicacoes_iot s ON u.lcu_key = s.lcu_key AND s.datahora_comunicacao = u.datahora_comunicacao
		LEFT JOIN dw.dim_lcu lcu ON lcu.lcu_key = u.lcu_key
		LEFT JOIN dw.dim_ponto_servico ps ON ps.ponto_servico_key = u.ponto_servico_key
		WHERE ps.idcomando <> 'Não preenchido' AND lcu.e_instalado = 'Instalado'
		GROUP BY ps.idcomando
		HAVING count(u.lcu_key) >= 12
		ORDER BY (date_trunc('second', min(u.interval_sem_comunicar))) DESC
	), alarme_descricao AS (
		SELECT
			CASE
				WHEN alarmes.interval_sem_comunicar >= '02:00:00'::interval THEN ((((('O comando de ID ' || alarmes.idcomando) || ' está há mais de ') || (EXTRACT(hour FROM alarmes.interval_sem_comunicar) + EXTRACT(day FROM alarmes.interval_sem_comunicar) * 24)) || ' horas e ') || EXTRACT(minute FROM alarmes.interval_sem_comunicar)) || ' minutos sem comunicar.'
				WHEN alarmes.porcentagem_quatro_horas >= 75 THEN ((('O comando de ID ' || alarmes.idcomando::text) || ' possui ') || alarmes.porcentagem_quatro_horas) || '% das LCUs sem comunicar há mais de 4 horas.'
			ELSE NULL
			END AS alarme
		FROM alarmes
	)
	SELECT alarme
	FROM alarme_descricao
	WHERE alarme IS NOT NULL;`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

// View para consultar Comandos elétricos do parque de Aracaju
// com falta de fase. É gerado um texto contendo o qual o comando
// e quantas luminárias estão com leitura de falta de fase.
// Foi adicionada uma restrição para evitar disparar alerta com
// poucos registros de falta de fase.
func AlertaFaltaFaseComando(dbpool *pgxpool.Pool) {
	UltimaComunicacaoIot(dbpool)
	query := `
	CREATE OR REPLACE VIEW tickets.alerta_comando_falta_fase AS
	WITH contagem_falta_fase AS (
		SELECT s.idcomando, count(l.lcu_key) FILTER (WHERE s.tensao < l.extremo_minimo) count_falta,
		avg(s.tensao) FILTER (WHERE s.tensao < l.extremo_minimo)::decimal(6,2) media_tensao_falta
		FROM dw.ultima_comunicacao_iot u
		JOIN dw.view_comunicacoes_iot s ON s.lcu_key = u.lcu_key
		AND s.datahora_comunicacao = u.datahora_comunicacao
		LEFT JOIN lookup.quartil_tensao_lcu l ON l.lcu_key = u.lcu_key
		WHERE s.idcomando <> 'Não preenchido'
		AND s.e_instalado = 'Instalado'
		AND u.datahora_comunicacao::date >= CURRENT_DATE - INTERVAL '3 day'
		GROUP BY s.idcomando
		HAVING count(l.lcu_key) FILTER (WHERE s.tensao < l.extremo_minimo) >= 4
		ORDER BY count_falta DESC
	)
	SELECT 'Falta de fase no comando de ID ' || idcomando || ', com '
	|| count_falta || ' LCUs com tensão inferior a ' || media_tensao_falta || ' V.' alarme
	FROM contagem_falta_fase;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func LCUSemComunciacaoIot(dbpool *pgxpool.Pool) {
	UltimaComunicacaoIot(dbpool)
	query := `
	CREATE OR REPLACE VIEW tickets.lcu_sem_comunicacao AS
	SELECT l.id_lcu, l.nome_lcu, l.deveui, l.lcu_key, l.id_exati_lcu,
		u.intervalo_sem_comunicacao, 'Sem Comunicação' categoria,
		l.latitude_lcu, l.longitude_lcu
	FROM dw.ultima_comunicacao_iot u
	LEFT JOIN dw.dim_lcu l ON l.lcu_key = u.lcu_key
	LEFT JOIN dw.dim_ponto_servico p ON p.ponto_servico_key = u.ponto_servico_key
	LEFT JOIN dw.ocorrencias_ip f ON f.ponto_servico_key = u.ponto_servico_key
	AND contagem_atendimento = 0 AND descricao_status_ocorrencia <> 'Excluída' AND f.descricao_tipo_solicitacao = 'Corretiva IPAD e IPAN'
	WHERE (CURRENT_TIMESTAMP::timestamp - u.datahora_comunicacao) >= INTERVAL '14 hour'
	AND NOT EXISTS (
		SELECT 1
		FROM dw.accfact_tickets_iot t
		WHERE t.lcu_key = l.lcu_key
		AND (
			t.status_ticket IN ('À distribuir', 'Em progresso') OR (t.status_ticket = 'Completo' AND t.datahora_conclusao > u.datahora_comunicacao)
		)
	);

	CREATE OR REPLACE VIEW tickets.fake_lcu_sem_comunicacao AS
	SELECT l.id_lcu, l.nome_lcu, l.deveui, l.lcu_key, l.id_exati_lcu,
		u.intervalo_sem_comunicacao, '_5_complete' novo_status,
		'Controlador voltou a comunicar' informacoes,
		3 nivel_prioridade, t.id_ticket
	FROM dw.ultima_comunicacao_iot u
	LEFT JOIN dw.dim_lcu l ON l.lcu_key = u.lcu_key
	LEFT JOIN dw.dim_ponto_servico p ON p.ponto_servico_key = u.ponto_servico_key
	JOIN dw.accfact_tickets_iot t ON
	t.lcu_key = u.lcu_key
	AND t.status_ticket = 'À distribuir'
	AND t.tipo_ticket = 'Sem Comunicação'
	WHERE (CURRENT_TIMESTAMP::timestamp - u.datahora_comunicacao) < INTERVAL '14 hour';
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func OcorrenciasParaRemoverExati(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW tickets.ocorrencias_para_remocao AS (
		SELECT f.id_ocorrencia, s.id_solicitacao, toso.descricao_status_ocorrencia, toso.descricao_origem_ocorrencia,
			toso.descricao_tipo_ocorrencia,
			CASE
				WHEN toso.foi_reprogramada = 'Sem reprogramação' AND ro.possui_reabertura = 'Ocorrência sem reabertura'
					THEN true
				ELSE false
			END possivel_excluir
		FROM dw.accfact_ocorrencias_ip f
		LEFT JOIN dw.dim_tipo_origem_status_ocorrencia toso
		ON toso.tipo_origem_status_key = f.tipo_origem_status_key
		LEFT JOIN dw.dim_reabertura_ocorrencia ro
		ON ro.reabertura_ocorrencia_key = f.reabertura_ocorrencia_key
		LEFT JOIN staging.solicitacoes_ip s ON
		s.id_ocorrencia = f.id_ocorrencia
		AND toso.descricao_origem_ocorrencia = s.descricao_origem_solicitacao
		WHERE contagem_atendimento = 0
		AND toso.descricao_origem_ocorrencia = 'Bright City'
		AND toso.descricao_status_ocorrencia = 'Sem ordem de serviço'
		AND NOT EXISTS (
			SELECT 1
			FROM dw.accfact_tickets_iot t
			WHERE t.ponto_servico_key = f.ponto_servico_key
			AND t.status_ticket = 'À distribuir'
		)
	);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func TempoMedioComunicacaoIot(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW tickets.tempo_medio_comunicacao_iot AS
	WITH delta_times AS (
		SELECT f.lcu_key, f.datahora_comunicacao - LAG(f.datahora_comunicacao) OVER (PARTITION BY f.lcu_key ORDER BY f.datahora_comunicacao) timedelta
		FROM dw.fato_comunicacoes_iot f
		JOIN dw.dim_lcu l ON l.lcu_key = f.lcu_key AND l.indicador_linha_valida = 'Corrente' AND l.e_instalado = 'Instalado'
	)
	SELECT lcu_key, AVG(timedelta) timedelta
	FROM delta_times
	WHERE timedelta < INTERVAL '15 hour'
	GROUP BY lcu_key
	ORDER BY timedelta;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func TicketsAtendidos(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW tickets.tickets_atendidos AS
	SELECT DISTINCT ON (t.id_ticket) t.id_ticket, l.id_lcu, l.deveui, '_5_complete' novo_status,
		'Concluindo o Ticket pelo atendimento na Exati ' || o.id_atendimento informacoes,
		2 nivel_prioridade
	FROM dw.accfact_tickets_iot t
	JOIN dw.dim_lcu l ON l.lcu_key = t.lcu_key
	AND l.e_instalado = 'Instalado'
	AND l.indicador_linha_valida = 'Corrente'
	AND t.status_ticket = 'À distribuir'
	JOIN dw.ocorrencias_ip o ON o.ponto_servico_key = t.ponto_servico_key
	AND t.ponto_servico_key <> -1
	AND o.descricao_tipo_solicitacao = 'Corretiva IPAD e IPAN'
	AND o.contagem_atendimento = 1
	AND o.datahora_atendimento > t.datahora_criacao
	AND o.descricao_status_atendimento <> 'Impossibilidade'
	ORDER BY t.id_ticket, o.id_atendimento
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

// Um ticket é um tipo de falha/ocorrência/alarme do
// sistema de telegestão. Falha no Driver indica que
// a luminária LED possui defeito no driver, sendo necessário
// intervenção em campo.
func TicketFalhaDriver(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW tickets.falhadriver_heuristico AS
	SELECT
		s.id_lcu,
		s.nome_lcu,
		s.deveui,
		s.id_ponto_servico,
		s.tipo_altura_poste,
		u.datahora_comunicacao,
		s.potencia,
		h.potencia_media AS heuristica_potencia_nominal,
		'Falha no Driver' AS categoria,
		s.latitude_lcu,
		s.longitude_lcu
	FROM dw.ultima_comunicacao_iot_noturna u
	JOIN dw.view_comunicacoes_iot s ON u.lcu_key = s.lcu_key AND s.datahora_comunicacao = u.datahora_comunicacao
	LEFT JOIN tickets.heuristica_potencia_nominal_lcu_v2 h ON h.lcu_key = u.lcu_key
	LEFT JOIN lookup.quartil_tensao_lcu q ON s.lcu_key = q.lcu_key
	WHERE s.potencia < (h.potencia_media * 0.5) AND s.potencia > 0 AND s.tensao > q.extremo_minimo
	AND NOT EXISTS (
		SELECT 1
		FROM dw.accfact_tickets_iot t
		WHERE t.lcu_key = u.lcu_key AND (
			t.status_ticket IN ('À distribuir', 'Em progresso') OR (
				t.status_ticket = 'Completo' AND t.datahora_conclusao > u.datahora_comunicacao
			)
		)
	)
	AND NOT EXISTS (
		SELECT 1
		FROM dw.ocorrencias_ip o
		WHERE o.datahora_atendimento >= u.datahora_comunicacao
		AND o.descricao_tipo_solicitacao = 'Corretiva IPAD e IPAN'
	);

	CREATE OR REPLACE VIEW tickets.fake_falhadriver AS
	SELECT
		t.id_ticket,
		s.nome_lcu,
		s.deveui,
		s.id_ponto_servico,
		s.tipo_altura_poste,
		u.datahora_comunicacao,
		s.potencia,
		h.potencia_media AS heuristica_potencia_nominal,
		'_5_complete' novo_status,
		'Ticket concluído com leitura de potência da LCU de ' || s.potencia::text || ' W' informacoes,
		3 nivel_prioridade
	FROM dw.ultima_comunicacao_iot_noturna u
	JOIN dw.view_comunicacoes_iot s ON u.lcu_key = s.lcu_key AND s.datahora_comunicacao = u.datahora_comunicacao
	LEFT JOIN tickets.heuristica_potencia_nominal_lcu_v2 h ON h.lcu_key = u.lcu_key
	JOIN dw.accfact_tickets_iot t ON t.lcu_key = s.lcu_key
	AND t.status_ticket = 'À distribuir'
	AND t.tipo_ticket = 'Falha no Driver'
	WHERE s.potencia > 0.6 * h.potencia_media
	AND s.potencia >= 34 -- Existem casos que a potência média heurística é próxima de zero.
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func TicketSensorDefeito(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW tickets.sensor_defeito AS
	WITH luminancia_media_ultimo_dia AS (
		SELECT f.lcu_key, f.ponto_servico_key, avg(f.luminancia) luminancia_media
		FROM dw.fato_comunicacoes_iot f
		WHERE datahora_comunicacao >= CURRENT_TIMESTAMP::timestamp - INTERVAL '2 day'
		AND EXTRACT(HOUR FROM datahora_comunicacao) BETWEEN 9 AND 16
		GROUP BY f.lcu_key, f.ponto_servico_key
		HAVING avg(f.luminancia) = 0
	)
	SELECT
		l.id_lcu,
		l.nome_lcu,
		l.deveui,
		p.id_ponto_servico,
		p.tipo_altura_poste,
		'Lâmp. Acesa Durante o Dia - Sensor com defeito' categoria,
		l.latitude_lcu,
		l.longitude_lcu
	FROM luminancia_media_ultimo_dia f
	JOIN dw.dim_lcu l ON l.lcu_key = f.lcu_key
	JOIN dw.dim_ponto_servico p ON p.ponto_servico_key = f.ponto_servico_key
	AND l.e_instalado = 'Instalado'
	AND l.indicador_linha_valida = 'Corrente'
	AND NOT EXISTS (
		SELECT 1
		FROM dw.accfact_tickets_iot t
		WHERE t.lcu_key = l.lcu_key
		AND (
			t.status_ticket = 'À distribuir' OR (
				t.status_ticket = 'Completo' AND t.datahora_conclusao::date = CURRENT_DATE
			)
		)
	);

	CREATE OR REPLACE VIEW tickets.fake_sensor_defeito AS
	WITH luminancia_media_ultimo_dia AS (
		SELECT f.lcu_key, avg(f.luminancia) AS luminancia_media
		FROM dw.fato_comunicacoes_iot f
		WHERE f.datahora_comunicacao >= (CURRENT_TIMESTAMP::timestamp - '2 days'::interval)
		AND EXTRACT(hour FROM f.datahora_comunicacao) BETWEEN 9 AND 16
		GROUP BY f.lcu_key
		HAVING avg(f.luminancia) = 0
	)
	SELECT t.id_ticket, l.id_lcu, l.deveui, '_6_canceled' novo_status, 'LCU está medindo luminância.' informacoes,
		3 nivel_prioridade
	FROM dw.accfact_tickets_iot t
	JOIN dw.dim_lcu l ON l.lcu_key = t.lcu_key
	AND l.e_instalado = 'Instalado'
	AND l.indicador_linha_valida = 'Corrente'
	AND t.status_ticket = 'À distribuir'
	AND t.tipo_ticket = 'Lâmp. Acesa Durante o Dia - Sensor com defeito'
	AND NOT EXISTS (
		SELECT 1
		FROM luminancia_media_ultimo_dia f
		WHERE f.lcu_key = t.lcu_key
	);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func UltimaComunicacaoIot(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW dw.ultima_comunicacao_iot AS
	WITH ultima AS (
		SELECT f.lcu_key, ponto_servico_key, MAX(datahora_comunicacao) datahora_comunicacao
		FROM dw.fato_comunicacoes_iot f
		JOIN dw.dim_lcu l ON l.lcu_key = f.lcu_key -- Não pode ser usado LEFT JOIN.
		AND l.indicador_linha_valida = 'Corrente' AND l.e_instalado = 'Instalado'
		GROUP BY f.lcu_key, ponto_servico_key
	)
	SELECT lcu_key, ponto_servico_key, datahora_comunicacao,
	CURRENT_TIMESTAMP::timestamp - datahora_comunicacao AS intervalo_sem_comunicacao,
	EXTRACT(epoch FROM CURRENT_TIMESTAMP::timestamp - datahora_comunicacao)::int / 60 minutos_sem_comunicar,
	FLOOR(EXTRACT(epoch FROM CURRENT_TIMESTAMP::timestamp - datahora_comunicacao) / 3600) horas_sem_comunicar
	FROM ultima;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func UltimaComunicacaoIotDiurna(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW dw.ultima_comunicacao_iot_diurna AS
	SELECT s.lcu_key, s.ponto_servico_key,
		max(s.datahora_comunicacao) AS datahora_comunicacao
	FROM dw.fato_comunicacoes_iot s
	JOIN dw.dim_lcu l ON s.lcu_key = l.lcu_key
	AND l.e_instalado = 'Instalado'
	AND l.indicador_linha_valida = 'Corrente'
	WHERE EXTRACT(hour FROM s.datahora_comunicacao) BETWEEN 6 AND 16
	AND s.datahora_comunicacao::date >= (CURRENT_DATE - '1 day'::interval)
	GROUP BY s.lcu_key, s.ponto_servico_key;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func UltimaComunicacaoIotNoturna(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW dw.ultima_comunicacao_iot_noturna AS
	SELECT s.lcu_key, s.ponto_servico_key,
		max(s.datahora_comunicacao) AS datahora_comunicacao
	FROM dw.fato_comunicacoes_iot s
	JOIN dw.dim_lcu l ON s.lcu_key = l.lcu_key
	AND l.e_instalado = 'Instalado'
	AND l.indicador_linha_valida = 'Corrente'
	WHERE s.nivel_dimerizacao > 0 AND (
		EXTRACT(hour FROM s.datahora_comunicacao) < 4 OR
		EXTRACT(hour FROM s.datahora_comunicacao) >= 20::numeric
	)
	AND s.datahora_comunicacao::date = CURRENT_DATE
	GROUP BY s.lcu_key, s.ponto_servico_key;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
