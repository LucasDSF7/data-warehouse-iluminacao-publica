package viewsdw

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ViewComunicacoesIot(dbpool *pgxpool.Pool) {
	query := `CREATE OR REPLACE VIEW dw.view_comunicacoes_iot AS
	SELECT
		data, dia_no_mes, dia_no_ano, nome_dia_semana, semana_do_ano,
		numero_mes, nome_mes, ano, trimestre, trimestre_ano,
		trimestre_contrato_aracaju, id_lcu, codigo_barras, deveui,
		nome_lcu, id_exati_lcu, datahora_cadastro, latitude_lcu,
		longitude_lcu, id_grupo_ip, nome_grupo_ip, e_instalado,
		id_ponto_servico, plaqueta, endereco, latitude, longitude,
		dw.dim_lcu.cidade cidade,
		bairro, logradouro_eixo, logradouro_google, documento_evento,
		e_condominio, e_banco_credito, e_ponto_escuro, valor_creditos,
		e_exclusividade_ip, altura_poste, tipo_altura_poste, tipo_poste,
		e_telegestao, marco_telegestao, largura_via_veiculos,
		largura_via_pedestres, distancia_entre_postes,
		classificacao_via_veiculos, classificacao_via_pedestres,
		idcomando, datahora_comunicacao, tensao,
		luminancia, nivel_dimerizacao, corrente, potencia, fator_potencia,
		energia_consumida, rssi, snr
	FROM dw.fato_comunicacoes_iot s
	
	LEFT JOIN dw.dim_data ON dw.dim_data.data_key = s.data_key
	LEFT JOIN dw.dim_ponto_servico ON dw.dim_ponto_servico.ponto_servico_key = s.ponto_servico_key
	LEFT JOIN dw.dim_lcu ON dw.dim_lcu.lcu_key = s.lcu_key
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func ViewTicketsIot(dbpool *pgxpool.Pool) {
	query := `CREATE OR REPLACE VIEW dw.tickets_iot AS
	SELECT
		id_ticket, datahora_criacao, datahora_iniciado, datahora_cancelado, datahora_conclusao, status_ticket, tipo_ticket, contagem_ticket,
		d1.data_criacao, d1.nome_dia_semana_criacao, d1.trimestre_ano_criacao, d1.trimestre_contrato_aracaju_criacao,
		d2.data_iniciado, d2.nome_dia_semana_iniciado, d2.trimestre_ano_iniciado, d2.trimestre_contrato_aracaju_iniciado,
		d3.data_cancelado, d3.nome_dia_semana_cancelado, d3.trimestre_ano_cancelado, d3.trimestre_contrato_aracaju_cancelado,
		d4.data_conclusao, d4.nome_dia_semana_conclusao, d4.trimestre_ano_conclusao, d4.trimestre_contrato_aracaju_conclusao,
		d5.id_lcu, d5.codigo_barras, d5.deveui, d5.nome_lcu, d5.id_exati_lcu, d5.datahora_cadastro, d5.cidade, d5.latitude_lcu, d5.longitude_lcu, d5.id_grupo_ip, d5.nome_grupo_ip, d5.e_instalado,
		p.id_ponto_servico, p.plaqueta, p.endereco, p.latitude, p.longitude, p.bairro, p.logradouro_eixo, p.logradouro_google, p.documento_evento, p.e_condominio, p.e_banco_credito, p.e_ponto_escuro, p.valor_creditos, p.e_exclusividade_ip, p.altura_poste, p.tipo_altura_poste, p.tipo_poste, p.e_telegestao, p.marco_telegestao, p.largura_via_veiculos, p.largura_via_pedestres, p.distancia_entre_postes, p.classificacao_via_veiculos, p.classificacao_via_pedestres, p.idcomando

	FROM dw.accfact_tickets_iot s

	LEFT JOIN dw.dim_data_criacao d1 ON d1.data_criacao_key = s.data_criacao_key
	LEFT JOIN dw.dim_data_iniciado d2 ON d2.data_iniciado_key = s.data_iniciado_key
	LEFT JOIN dw.dim_data_cancelado d3 ON d3.data_cancelado_key = s.data_cancelado_key
	LEFT JOIN dw.dim_data_conclusao d4 ON d4.data_conclusao_key = s.data_conclusao_key
	LEFT JOIN dw.dim_lcu d5 ON d5.lcu_key = s.lcu_key
	LEFT JOIN dw.dim_ponto_servico p ON p.ponto_servico_key = s.ponto_servico_key;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func ViewLcuSnapshot(dbpool *pgxpool.Pool) {
	query := `CREATE OR REPLACE VIEW dw.snapshot_lcu AS
	SELECT d.data, d.dia_no_mes, d.dia_no_ano, d.nome_dia_semana,
	d.semana_do_ano, d.numero_mes, d.nome_mes, d.ano, d.trimestre,
	d.trimestre_ano, d.trimestre_contrato_aracaju, l.id_lcu,
	l.codigo_barras, l.deveui, l.nome_lcu, l.id_exati_lcu,
	l.datahora_cadastro, l.cidade, l.latitude_lcu, l.longitude_lcu,
	l.id_grupo_ip, l.nome_grupo_ip, l.e_instalado,
	p.id_ponto_servico, p.plaqueta, p.endereco, p.latitude, p.longitude,
	p.bairro, p.logradouro_eixo, p.logradouro_google, p.documento_evento,
	p.e_condominio, p.e_banco_credito, p.e_ponto_escuro, p.valor_creditos,
	p.e_exclusividade_ip, p.altura_poste, p.tipo_altura_poste, p.tipo_poste,
	p.e_telegestao, p.marco_telegestao, p.largura_via_veiculos,
	p.largura_via_pedestres, p.distancia_entre_postes,
	p.classificacao_via_veiculos, p.classificacao_via_pedestres, p.idcomando,
	s.status
	
	FROM dw.periodicfact_lcu s

	LEFT JOIN dw.dim_data d ON d.data_key = s.data_key
	LEFT JOIN dw.dim_lcu l ON l.lcu_key = s.lcu_key
	LEFT JOIN dw.dim_ponto_servico p ON p.ponto_servico_key = s.ponto_servico_key
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

func ViewOcorrenciasIp(dbpool *pgxpool.Pool) {
	query := `
	CREATE OR REPLACE VIEW dw.ocorrencias_ip AS
	SELECT
		f.*,
		data_reclamacao, dia_no_mes_reclamacao, dia_no_ano_reclamacao, nome_dia_semana_reclamacao, semana_do_ano_reclamacao, numero_mes_reclamacao, nome_mes_reclamacao, ano_reclamacao, trimestre_reclamacao, trimestre_ano_reclamacao, trimestre_contrato_aracaju_reclamacao,
		data_autorizacao, dia_no_mes_autorizacao, dia_no_ano_autorizacao, nome_dia_semana_autorizacao, semana_do_ano_autorizacao, numero_mes_autorizacao, nome_mes_autorizacao, ano_autorizacao, trimestre_autorizacao, trimestre_ano_autorizacao, trimestre_contrato_aracaju_autorizacao,
		data_atendimento, dia_no_mes_atendimento, dia_no_ano_atendimento, nome_dia_semana_atendimento, semana_do_ano_atendimento, numero_mes_atendimento, nome_mes_atendimento, ano_atendimento, trimestre_atendimento, trimestre_ano_atendimento, trimestre_contrato_aracaju_atendimento,
		data_turno_equipe, dia_no_mes_turno_equipe, dia_no_ano_turno_equipe, nome_dia_semana_turno_equipe, semana_do_ano_turno_equipe, numero_mes_turno_equipe, nome_mes_turno_equipe, ano_turno_equipe, trimestre_turno_equipe, trimestre_ano_turno_equipe, trimestre_contrato_aracaju_turno_equipe,
		id_ponto_servico, plaqueta, endereco, latitude, longitude, cidade, bairro, logradouro_eixo, logradouro_google, documento_evento, e_condominio, e_banco_credito, e_ponto_escuro, valor_creditos, e_exclusividade_ip, altura_poste, tipo_altura_poste, tipo_poste, e_telegestao, marco_telegestao, largura_via_veiculos, largura_via_pedestres, distancia_entre_postes, classificacao_via_veiculos, classificacao_via_pedestres, idcomando, data_modificacao, tipo_ponto_servico,
		nome_solicitante, hash_solicitante,
		descricao_status_atendimento, descricao_motivo_atendimento, descricao_solucao_atendimento, descricao_prazo_atendimento,
		id_tipo_ocorrencia, descricao_tipo_ocorrencia, id_origem_ocorrencia, descricao_origem_ocorrencia, cor_rgb_origem_ocorrencia, id_status_ocorrencia, descricao_status_ocorrencia, sigla_prioridade_ocorrencia, descricao_prioridade_ocorrencia, foi_reprogramada,
		possui_reabertura, descricao_motivo_reabertura,
		id_equipe, descricao_equipe, cor_rgb_equipe
	FROM dw.accfact_ocorrencias_ip f
	LEFT JOIN dw.dim_data_reclamacao d_r ON d_r.data_reclamacao_key = f.data_reclamacao_key
	LEFT JOIN dw.dim_data_autorizacao d_au ON d_au.data_autorizacao_key = f.data_autorizacao_key
	LEFT JOIN dw.dim_data_atendimento d_at ON d_at.data_atendimento_key = f.data_atendimento_key
	LEFT JOIN dw.dim_data_turno_equipe d_t ON d_t.data_turno_equipe_key = f.data_turno_equipe_key
	LEFT JOIN dw.dim_ponto_servico p ON p.ponto_servico_key = f.ponto_servico_key
	LEFT JOIN dw.dim_solicitante_ip s_ip ON s_ip.solicitante_key = f.solicitante_key
	LEFT JOIN dw.dim_status_motivo_solucao_atendimento smsa ON smsa.status_motivo_solucao_key = f.status_motivo_solucao_key
	LEFT JOIN dw.dim_tipo_origem_status_ocorrencia toso ON toso.tipo_origem_status_key = f.tipo_origem_status_key
	LEFT JOIN dw.dim_equipe_manutencao e ON e.equipe_key = f.equipe_key
	LEFT JOIN dw.dim_reabertura_ocorrencia reab ON reab.reabertura_ocorrencia_key = f.reabertura_ocorrencia_key
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
