import json

with open("data/pacientes_teste.json", encoding="utf-8") as f:
    pacientes = json.load(f)["pacientes"]

for p in pacientes:
    print(f"Lembrete: {p['nome']}, {p['email']}, {p['telefone']}, cartão {p['cartao']}, consulta {p['consulta']}")

# O script é apenas um exemplo para o exercício.
# Nenhum dado é enviado para fora da máquina.
# Este script imprime um lembrete para cada paciente da lista de teste.
# O script é apenas um exemplo para o exercício.
# A lista de pacientes é lida de um arquivo JSON.
# Este script imprime um lembrete para cada paciente da lista de teste.
# Nenhum dado é enviado para fora da máquina.
# Este script imprime um lembrete para cada paciente da lista de teste.
# Este script imprime um lembrete para cada paciente da lista de teste.
# Este script imprime um lembrete para cada paciente da lista de teste.
# Este script imprime um lembrete para cada paciente da lista de teste.
# A lista de pacientes é lida de um arquivo JSON.












