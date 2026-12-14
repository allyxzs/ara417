package main

import "encoding/json"

// Exemplo embutido determinístico: o molde de um pedido de loja e quatro
// peças (payloads) — duas aprovadas, duas reprovadas com violações
// conhecidas. É o mesmo exemplo da demo, da web e do gráfico.

const demoSchemaJSON = `{
  "title": "Pedido",
  "type": "object",
  "additionalProperties": false,
  "required": ["id", "cliente", "itens", "status", "total"],
  "properties": {
    "id": {"type": "string", "format": "uuid"},
    "cliente": {
      "type": "object",
      "additionalProperties": false,
      "required": ["nome", "email"],
      "properties": {
        "nome": {"type": "string"},
        "email": {"type": "string", "format": "email"}
      }
    },
    "itens": {
      "type": "array",
      "items": {
        "type": "object",
        "additionalProperties": false,
        "required": ["sku", "qtd", "preco"],
        "properties": {
          "sku": {"type": "string"},
          "qtd": {"type": "integer"},
          "preco": {"type": "number"}
        }
      }
    },
    "status": {"type": "string", "enum": ["novo", "pago", "enviado"]},
    "total": {"type": "number"},
    "cupom": {"type": "string"},
    "observacao": {"type": "string"}
  }
}`

const demoPayloadsJSON = `[
  {
    "id": "3f6b2a90-1c4d-4e8a-9b2f-0a1b2c3d4e5f",
    "cliente": {"nome": "Marina Duarte", "email": "marina@exemplo.com.br"},
    "itens": [{"sku": "FLG-40", "qtd": 2, "preco": 59.9}],
    "status": "pago",
    "total": 119.8
  },
  {
    "id": "abc",
    "cliente": {"nome": "João Prado", "email": "sem-arroba"},
    "itens": [{"sku": "FLG-40", "qtd": "2", "preco": 59.9}],
    "status": "cancelado",
    "total": 119.8,
    "desconto": 10
  },
  {
    "id": "7a1c9e20-5b3f-4d6a-8e1c-2f3a4b5c6d7e",
    "cliente": {"nome": "Lúcia Mendes"},
    "itens": [{"sku": "EIX-12", "qtd": 1, "preco": 240}],
    "status": "novo"
  },
  {
    "id": "9d8c7b6a-5e4f-4a3b-2c1d-0e9f8a7b6c5d",
    "cliente": {"nome": "Rafael Teles", "email": "rafael@exemplo.com.br"},
    "itens": [{"sku": "POL-08", "qtd": 3, "preco": 35.5}],
    "status": "enviado",
    "total": 106.5,
    "cupom": "BEMVINDO10"
  }
]`

// DemoSchema devolve o schema do exemplo já interpretado.
func DemoSchema() *Schema {
	s, err := ParseSchema([]byte(demoSchemaJSON))
	if err != nil {
		panic(err) // exemplo embutido: erro aqui é bug, não entrada do usuário
	}
	return s
}

// DemoPayloads devolve os quatro payloads do exemplo.
func DemoPayloads() []any {
	var payloads []any
	if err := json.Unmarshal([]byte(demoPayloadsJSON), &payloads); err != nil {
		panic(err)
	}
	return payloads
}

// DemoReport é a ficha de inspeção do exemplo embutido.
func DemoReport() Report {
	return Analyze(DemoSchema(), DemoPayloads())
}
