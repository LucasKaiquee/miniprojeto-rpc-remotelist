# RemoteList RPC 
Este projeto implementa um sistema baseado em RPC que permite que múltiplos clientes manipulem listas remotas de inteiros. O servidor mantém as listas em memória, registra alterações em log e realiza snapshots periódicos para garantir persistência mesmo após reinicialização. As operações disponibilizadas são: `Append`, `Get`, `Remove` e `Size`.

## Características Principais
- Comunicação síncrona entre cliente e servidor  
- Persistência por **logs** e **snapshot**  
- Suporte a múltiplas listas e clientes   
- Recuperação automática do estado após queda ou reinício  

## Discussão Sobre Limitações
Após testes com vários clientes acessando listas ao mesmo tempo, o sistema manteve a consistência nas operações, já que o uso de bloqueios garante que inserções, remoções e consultas ocorram de forma ordenada. Entretanto, a escalabilidade é limitada por depender de um único servidor central, o que pode gerar concorrência em operações que requerem sincronização, especialmente durante gravações no log ou criação de snapshots. Em relação à disponibilidade, o sistema depende do servidor estar ativo, se ele parar, os clientes não conseguem continuar operando, mesmo que o estado seja recuperado quando o servidor retorna.

## Pontos de Falha e Tratamento
Corrupção do log e indisponibilidade do servidor pode ser um ponto de falha. O mecanismo de log e snapshot permite reconstruir o estado atual, mas não há redundância nem tolerância automática a falhas e a recuperação não é imediata.

## Possíveis Melhorias
A escalabilidade pode ser aprimorada distribuindo listas entre vários servidores, replicando o estado. Contudo, essas mudanças podem impactar na consistência e na disponibilidade, a replicação pode introduzir atraso na sincronização, e o particionamento pode exigir coordenação adicional. Assim, qualquer evolução exigirá equilíbrio.
