package transformload

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func UpdateInsertDimLcu(dbpool *pgxpool.Pool, cidade string) {
	query := `UPDATE dw.dim_lcu t
		SET indicador_linha_valida = 'Expirado',
		data_expiracao_linha = GREATEST(data_validacao_linha, (CURRENT_DATE - INTERVAL '1 day')::date)
		FROM staging.comunicacoes_iot s
		WHERE t.deveui = s.deveui
		AND t.indicador_linha_valida = 'Corrente'
		AND (
			t.codigo_barras IS DISTINCT FROM s.codigo_barras OR
			t.nome_lcu IS DISTINCT FROM s.nome_lcu OR
			t.id_exati_lcu IS DISTINCT FROM s.id_exati_lcu OR
			t.latitude_lcu IS DISTINCT FROM s.latitude_lcu OR
			t.longitude_lcu IS DISTINCT FROM s.longitude_lcu OR
			t.id_grupo_ip IS DISTINCT FROM s.id_grupo_ip OR
			t.nome_grupo_ip IS DISTINCT FROM s.nome_grupo_ip
		);

		INSERT INTO dw.dim_lcu (
			id_lcu, codigo_barras, deveui, nome_lcu,
			id_exati_lcu, datahora_cadastro, cidade_lcu, latitude_lcu,
			longitude_lcu, id_grupo_ip, nome_grupo_ip, e_instalado,
			data_validacao_linha
		)
		SELECT DISTINCT
			s.id_lcu,
			s.codigo_barras,
			s.deveui,
			s.nome_lcu,
			s.id_exati_lcu,
			s.datahora_cadastro,
			'%s',
			s.latitude_lcu,
			s.longitude_lcu,
			s.id_grupo_ip,
			s.nome_grupo_ip,
			'Instalado',
			CURRENT_DATE
		FROM staging.comunicacoes_iot s
		WHERE NOT EXISTS (
			SELECT 1
			FROM dw.dim_lcu t
			WHERE t.deveui = s.deveui
			AND t.indicador_linha_valida = 'Corrente'
		);

		WITH removed_iot AS (
			UPDATE dw.dim_lcu t
			SET indicador_linha_valida = 'Expirado',
			data_expiracao_linha = GREATEST(data_validacao_linha, (CURRENT_DATE - INTERVAL '1 day')::date)
			WHERE NOT EXISTS (
				SELECT 1
				FROM staging.comunicacoes_iot s
				WHERE t.deveui = s.deveui
			)
			AND t.indicador_linha_valida = 'Corrente'
			AND t.lcu_key IS DISTINCT FROM -1
			AND t.e_instalado = 'Instalado'
			RETURNING id_lcu, codigo_barras, deveui, nome_lcu,
				id_exati_lcu, datahora_cadastro, cidade_lcu, latitude_lcu,
				longitude_lcu, id_grupo_ip, nome_grupo_ip, e_instalado,
				data_validacao_linha
		)
		INSERT INTO dw.dim_lcu (
			id_lcu, codigo_barras, deveui, nome_lcu,
			id_exati_lcu, datahora_cadastro, cidade_lcu, latitude_lcu,
			longitude_lcu, id_grupo_ip, nome_grupo_ip, e_instalado,
			data_validacao_linha
		)
		SELECT
			s.id_lcu,
			s.codigo_barras,
			s.deveui,
			s.nome_lcu,
			s.id_exati_lcu,
			s.datahora_cadastro,
			'%s',
			s.latitude_lcu,
			s.longitude_lcu,
			s.id_grupo_ip,
			s.nome_grupo_ip,
			'Não instalado',
			CURRENT_DATE
		FROM removed_iot s;
	`
	_, err := dbpool.Exec(context.Background(), fmt.Sprintf(query, cidade, cidade))
	if err != nil {
		fmt.Println(err)
	}
}

func MergeDimMateriais(dbpool *pgxpool.Pool) {
	query := `
	MERGE INTO dw.dim_materiais_ip m
	USING (
		SELECT *
		FROM staging.materiais_ip
	) AS s
	ON s.id_material = m.id_material
	WHEN MATCHED AND (
		COALESCE(s.codigo_material, 'Indefinido') IS DISTINCT FROM m.codigo_material OR
		COALESCE(s.codigo_auxiliar_material, 'Indefinido') IS DISTINCT FROM m.codigo_auxiliar_material OR
		COALESCE(s.descricao_material, 'Indefinido') IS DISTINCT FROM m.descricao_material OR
		COALESCE(s.id_unidade_mediacao_material, -1) IS DISTINCT FROM m.id_unidade_mediacao_material OR
		COALESCE(s.sigla_unidade_medicao_material, 'Indefinido') IS DISTINCT FROM m.sigla_unidade_medicao_material OR
		COALESCE(s.descricao_unidade_medicao_material, 'Indefinido') IS DISTINCT FROM m.descricao_unidade_medicao_material OR
		COALESCE(s.id_familia_material, -1) IS DISTINCT FROM m.id_familia_material OR
		COALESCE(s.codigo_familia_material, 'Indefinido') IS DISTINCT FROM m.codigo_familia_material OR
		COALESCE(s.descricao_familia_material, 'Indefinido') IS DISTINCT FROM m.descricao_familia_material OR
		COALESCE(s.id_tipo_material, -1) IS DISTINCT FROM m.id_tipo_material OR
		COALESCE(s.sigla_tipo_material, 'Indefinido') IS DISTINCT FROM m.sigla_tipo_material OR
		COALESCE(s.descricao_tipo_material, 'Indefinido') IS DISTINCT FROM m.descricao_tipo_material
	) THEN
	UPDATE SET
		codigo_material = COALESCE(s.codigo_material, 'Indefinido'),
		codigo_auxiliar_material = COALESCE(s.codigo_auxiliar_material, 'Indefinido'),
		descricao_material = COALESCE(s.descricao_material, 'Indefinido'),
		id_unidade_mediacao_material = COALESCE(s.id_unidade_mediacao_material, -1),
		sigla_unidade_medicao_material = COALESCE(s.sigla_unidade_medicao_material, 'Indefinido'),
		descricao_unidade_medicao_material = COALESCE(s.descricao_unidade_medicao_material, 'Indefinido'),
		id_familia_material = COALESCE(s.id_familia_material, -1),
		codigo_familia_material = COALESCE(s.codigo_familia_material, 'Indefinido'),
		descricao_familia_material = COALESCE(s.descricao_familia_material, 'Indefinido'),
		id_tipo_material = COALESCE(s.id_tipo_material, -1),
		sigla_tipo_material = COALESCE(s.sigla_tipo_material, 'Indefinido'),
		descricao_tipo_material = COALESCE(s.descricao_tipo_material, 'Indefinido')
	WHEN NOT MATCHED THEN
	INSERT (
		id_material, codigo_material, codigo_auxiliar_material,
		descricao_material, id_unidade_mediacao_material,
		sigla_unidade_medicao_material, descricao_unidade_medicao_material,
		id_familia_material, codigo_familia_material, descricao_familia_material,
		id_tipo_material, sigla_tipo_material, descricao_tipo_material
	)
	VALUES (
		COALESCE(s.id_material, -1), COALESCE(s.codigo_material, 'Indefinido'),
		COALESCE(s.codigo_auxiliar_material, 'Indefinido'),
		COALESCE(s.descricao_material, 'Indefinido'),
		COALESCE(s.id_unidade_mediacao_material, -1),
		COALESCE(s.sigla_unidade_medicao_material, 'Indefinido'),
		COALESCE(s.descricao_unidade_medicao_material, 'Indefinido'),
		COALESCE(s.id_familia_material, -1),
		COALESCE(s.codigo_familia_material, 'Indefinido'),
		COALESCE(s.descricao_familia_material, 'Indefinido'),
		COALESCE(s.id_tipo_material, -1),
		COALESCE(s.sigla_tipo_material, 'Indefinido'),
		COALESCE(s.descricao_tipo_material, 'Indefinido')
	);
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}

// Extração de dados do sistema da Exati para table de staging genérica
// com todas colunas tipo TEXT. Necessário casting para types apropriádos.
func MergeDimPontoServico(dbpool *pgxpool.Pool) {
	query := `MERGE INTO dw.dim_ponto_servico t
	USING staging.ponto_servico s
	ON t.id_ponto_servico = s."ID Ponto de serviço"::integer
	WHEN MATCHED AND (
		t.plaqueta IS DISTINCT FROM COALESCE(s."Número de identificação", 'Não informado') OR
		t.endereco IS DISTINCT FROM INITCAP(COALESCE(s."Endereço", 'Não informado')) OR
		t.latitude IS DISTINCT FROM s."Latitude"::float OR
		t.longitude IS DISTINCT FROM s."Longitude"::float OR
		t.bairro IS DISTINCT FROM INITCAP(COALESCE(s."Bairro - Atributo do ponto", 'Não informado')) OR
		t.logradouro_eixo IS DISTINCT FROM INITCAP(COALESCE(s."Logradouro Eixo", 'Não informado')) OR
		t.logradouro_google IS DISTINCT FROM INITCAP(COALESCE(s."Logradouro Google", 'Não informado')) OR
		t.documento_evento IS DISTINCT FROM COALESCE(s."Documento Evento", 'Não preenchido') OR
		t.e_condominio IS DISTINCT FROM COALESCE(s."Condominio", 'Não') OR
		t.e_banco_credito IS DISTINCT FROM COALESCE(s."Banco de Crédito", 'Não') OR
		t.e_ponto_escuro IS DISTINCT FROM COALESCE(s."Ponto Escuro", 'Não') OR
		t.valor_creditos IS DISTINCT FROM COALESCE(REPLACE(REPLACE(s."Créditos", ',', '.'), '-', '0.0')::DECIMAL(5,2), 0.00) OR
		t.e_exclusividade_ip IS DISTINCT FROM COALESCE(s."Exclusividade IP", 'Não') OR
		t.altura_poste IS DISTINCT FROM COALESCE(s."Altura do Poste"::DECIMAL(4,1), 0.0) OR
		t.tipo_poste IS DISTINCT FROM COALESCE(s."Tipo do Poste", 'Não informado') OR
		t.e_telegestao IS DISTINCT FROM COALESCE(s."Telegestão", 'Não') OR
		t.marco_telegestao IS DISTINCT FROM COALESCE(s."Marco", 'Sem telegestão') OR
		t.largura_via_veiculos IS DISTINCT FROM COALESCE(s."Largura da via veículo"::DECIMAL(4,1), 0.0) OR
		t.largura_via_pedestres IS DISTINCT FROM COALESCE(s."Largura Via Pedestres"::DECIMAL(4,1), 0.0) OR
		t.distancia_entre_postes IS DISTINCT FROM COALESCE(s."Distância Entre Postes"::DECIMAL(4,1), 0.0) OR
		t.classificacao_via_veiculos IS DISTINCT FROM COALESCE(s."Classe de iluminação da via de veículos", 'Não se aplica') OR
		t.classificacao_via_pedestres IS DISTINCT FROM COALESCE(s."Classe de Iluminação da Via Pedestre", 'Não se aplica') OR
		t.idcomando IS DISTINCT FROM COALESCE(s."idComando", 'Não preenchido')
	) THEN
	 UPDATE SET
	 plaqueta = COALESCE(s."Número de identificação", t.plaqueta),
	 endereco = INITCAP(COALESCE(s."Endereço", t.endereco)),
	 latitude = COALESCE(s."Latitude"::float, t.latitude),
	 longitude = COALESCE(s."Longitude"::float, t.longitude),
	 bairro = INITCAP(COALESCE(s."Bairro - Atributo do ponto", t.bairro)),
	 logradouro_eixo = INITCAP(COALESCE(s."Logradouro Eixo", t.logradouro_eixo)),
	 logradouro_google = INITCAP(COALESCE(s."Logradouro Google", t.logradouro_google)),
	 documento_evento = COALESCE(s."Documento Evento", t.documento_evento),
	 e_condominio = COALESCE(s."Condominio", t.e_condominio),
	 e_banco_credito = COALESCE(s."Banco de Crédito", t.e_banco_credito),
	 e_ponto_escuro = COALESCE(s."Ponto Escuro", t.e_ponto_escuro),
	 valor_creditos = COALESCE(REPLACE(REPLACE(s."Créditos", ',', '.'), '-', '0.0')::DECIMAL(5,2), t.valor_creditos),
	 e_exclusividade_ip = COALESCE(s."Exclusividade IP", t.e_exclusividade_ip),
	 altura_poste = COALESCE(s."Altura do Poste"::DECIMAL(4,1), t.altura_poste),
	 tipo_poste = COALESCE(s."Tipo do Poste", t.tipo_poste),
	 e_telegestao = COALESCE(s."Telegestão", t.e_telegestao),
	 marco_telegestao = COALESCE(s."Marco", t.marco_telegestao),
	 largura_via_veiculos = COALESCE(s."Largura da via veículo"::DECIMAL(4,1), t.largura_via_veiculos),
	 largura_via_pedestres = COALESCE(s."Largura Via Pedestres"::DECIMAL(4,1), t.largura_via_pedestres),
	 distancia_entre_postes = COALESCE(s."Distância Entre Postes"::DECIMAL(4,1), t.distancia_entre_postes),
	 classificacao_via_veiculos = COALESCE(s."Classe de iluminação da via de veículos", t.classificacao_via_veiculos),
	 classificacao_via_pedestres = COALESCE(s."Classe de Iluminação da Via Pedestre", t.classificacao_via_pedestres),
	 idcomando = COALESCE(s."idComando", t.idcomando),
	 tipo_altura_poste = CASE
	 	WHEN COALESCE(s."Altura do Poste"::DECIMAL(4,1), 0.0) <= 12 THEN 'Poste baixo'
		ELSE 'Poste alto'
		END,
	 data_modificacao = CURRENT_DATE
	WHEN NOT MATCHED THEN
	INSERT (
		id_ponto_servico,
		plaqueta,
		endereco,
		latitude,
		longitude,
		cidade,
		bairro,
		logradouro_eixo,
		logradouro_google,
		documento_evento,
		e_condominio,
		e_banco_credito,
		e_ponto_escuro,
		valor_creditos,
		e_exclusividade_ip,
		altura_poste,
		tipo_altura_poste,
		tipo_poste,
		e_telegestao,
		marco_telegestao,
		largura_via_veiculos,
		largura_via_pedestres,
		distancia_entre_postes,
		classificacao_via_veiculos,
		classificacao_via_pedestres,
		idcomando
	)
	VALUES (
		s."ID Ponto de serviço"::integer,
		COALESCE(s."Número de identificação", 'Não informado'),
		INITCAP(COALESCE(s."Endereço", 'Não informado')),
		s."Latitude"::float,
		s."Longitude"::float,
		'Aracaju',
		INITCAP(COALESCE(s."Bairro - Atributo do ponto", 'Não informado')),
		INITCAP(COALESCE(s."Logradouro Eixo", 'Não informado')),
		INITCAP(COALESCE(s."Logradouro Google", 'Não informado')),
		COALESCE(s."Documento Evento", 'Não preenchido'),
		COALESCE(s."Condominio", 'Não'),
		COALESCE(s."Banco de Crédito", 'Não'),
		COALESCE(s."Ponto Escuro", 'Não'),
		COALESCE(REPLACE(REPLACE(s."Créditos", ',', '.'), '-', '0.0')::DECIMAL(5,2), 0.00),
		COALESCE(s."Exclusividade IP", 'Não'),
		COALESCE(s."Altura do Poste"::DECIMAL(4,1), 0.0),
		CASE 
            WHEN COALESCE(s."Altura do Poste"::DECIMAL(4,1), 0.0) <= 12 THEN 'Poste baixo'
            ELSE 'Poste alto'
        END,
		COALESCE(s."Tipo do Poste", 'Não informado'),
		COALESCE(s."Telegestão", 'Não'),
		COALESCE(s."Marco", 'Sem telegestão'),
		COALESCE(s."Largura da via veículo"::DECIMAL(4,1), 0.0),
		COALESCE(s."Largura Via Pedestres"::DECIMAL(4,1), 0.0),
		COALESCE(s."Distância Entre Postes"::DECIMAL(4,1), 0.0),
		COALESCE(s."Classe de iluminação da via de veículos", 'Não se aplica'),
		COALESCE(s."Classe de Iluminação da Via Pedestre", 'Não se aplica'),
		COALESCE(s."idComando", 'Não preenchido')
	);

	UPDATE dw.dim_ponto_servico
	SET data_modificacao = CURRENT_DATE
	WHERE ponto_servico_key = -1;

	TRUNCATE TABLE staging.ponto_servico;
	`
	_, err := dbpool.Exec(context.Background(), query)
	if err != nil {
		fmt.Println(err)
	}
}
