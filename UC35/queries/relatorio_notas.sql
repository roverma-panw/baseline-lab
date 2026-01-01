-- Relatório de notas (só leitura)
SELECT a.turma, ROUND(AVG(n.valor), 1) AS media
FROM notas n JOIN alunos a ON a.id = n.aluno_id
GROUP BY a.turma
ORDER BY a.turma;

-- consulta 1
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 2
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 3
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 4
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 5
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 6
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 7
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 8
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 9
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 10
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 11
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 12
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 13
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 14
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 15
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 16
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 17
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 18
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 19
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 20
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 21
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 22
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 23
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 24
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 25
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 26
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 27
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 28
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 29
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 30
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 31
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 32
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 33
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 34
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 35
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 36
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 37
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 38
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 39
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 40
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 41
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 42
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 43
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 44
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 45
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 46
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 47
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 48
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 49
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 50
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 51
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 52
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 53
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 54
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 55
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 56
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 57
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 58
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 59
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 60
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 61
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 62
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 63
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 64
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 65
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 66
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 67
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 68
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 69
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 70
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 71
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 72
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 73
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 74
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 75
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 76
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 77
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 78
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 79
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 80
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 81
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 82
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 83
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 84
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 85
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 86
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 87
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 88
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 89
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 90
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 91
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 92
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 93
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 94
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 95
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 96
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 97
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 98
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 99
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 100
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 101
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 102
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 103
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 104
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 105
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 106
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 107
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 108
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 109
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 110
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 111
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 112
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 113
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 114
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 115
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 116
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 117
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 118
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 119
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 120
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 121
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 122
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 123
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 124
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 125
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 126
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 127
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 128
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 129
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 130
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 131
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 132
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 133
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 134
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 135
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 136
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 137
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 138
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 139
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 140
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 141
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 142
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 143
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 144
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 145
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 146
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 147
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 148
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 149
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 150
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 151
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 152
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 153
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 154
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 155
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 156
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 157
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 158
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 159
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 160
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 161
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 162
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 163
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 164
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 165
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 166
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 167
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 168
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 169
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 170
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 171
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 172
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 173
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 174
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 175
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 176
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 177
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 178
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 179
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 180
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 181
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 182
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 183
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 184
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 185
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 186
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 187
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 188
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 189
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 190
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 191
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 192
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 193
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 194
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 195
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 196
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 197
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 198
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 199
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 200
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 201
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 202
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 203
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 204
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 205
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 206
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 207
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 208
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 209
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 210
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 211
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 212
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 213
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 214
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 215
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 216
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 217
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 218
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 219
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 220
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 221
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 222
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 223
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 224
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 225
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 226
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 227
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 228
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 229
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 230
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 231
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 232
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
-- consulta 233
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Português' AND periodo = 2 GROUP BY periodo;
-- consulta 234
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Ciências' AND periodo = 3 GROUP BY periodo;
-- consulta 235
SELECT periodo, COUNT(*) AS total FROM notas WHERE disciplina = 'Matemática' AND periodo = 1 GROUP BY periodo;
                                                                                            
