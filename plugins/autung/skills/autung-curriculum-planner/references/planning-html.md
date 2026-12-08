# Planificación en HTML

Elige las plantillas según el nivel acordado en la solicitud. Usa el mapa curricular y el diseño de aprendizaje para mantener los objetivos, la secuencia y las evidencias alineados. Genera cada página como un fragmento HTML.

Si el proyecto combina circuito y programación, indica en qué clases se trabaja cada parte, los minutos asignados y cómo el estudiante comprobará que ambas funcionan juntas. En Primaria, intégralo en el desafío y sus indicadores. En Bachillerato, Media General y Secundaria, inclúyelo en las estrategias metodológicas y los indicadores del tramo correspondiente.

## Primaria

- **`curriculum-plan.html`** · Usa la [plantilla de planificación de Primaria](../assets/templates/primary-curriculum-plan-template.html). Resume el proyecto, el nivel y los recursos confirmados en el subtítulo. Presenta el objetivo general, las competencias técnicas y la pregunta motivadora. Describe el desafío integrador acordado y el resultado que se espera. Completa los indicadores de logro, los instrumentos utilizables y la rúbrica de cuatro niveles. Si hay un trayecto adicional aprobado, incorpora sus competencias e indicadores en los bloques opcionales y repite la tabla para su rúbrica cuando corresponda. Si no lo hay, retira los bloques opcionales completos.
- **`pedagogical-objectives.html`** · Usa la [plantilla de objetivos pedagógicos](../assets/templates/pedagogical-objectives-template.html). Expresa el mismo objetivo general y organiza las competencias específicas en las categorías pertinentes del mapa. En el desafío identifica el producto y qué se entregará o demostrará. Resume la progresión en el orden aprobado y describe las estrategias tomadas del diseño de aprendizaje. Vincula criterios observables con las evidencias del mapa. En la proyección formativa explica a qué aprendizajes prepara la secuencia según el diseño. En el recordatorio docente indica cómo el estudiante revisará su avance y qué puede observar un adulto si acompaña la actividad.

Usa las competencias, criterios y ejemplos del curso actual. Incorpora contenidos como ciudadanía digital, derechos de autor o sesgos de IA cuando formen parte del alcance acordado.

## Bachillerato, Media General y Secundaria

Usa la [plantilla institucional](../assets/templates/curriculum-plan-template.html) para `curriculum-plan.html`. La primera parte presenta el proyecto y la matriz institucional. La segunda detalla los objetivos, las competencias y la evaluación del mismo plan.

### Matriz institucional

Organiza una fila por eje, bloque o tramo de clases que comparta contenido y evaluación. Conserva el orden del mapa e indica en «Tejido temático» el eje y las clases correspondientes cuando el plan tenga clases numeradas.

| Columna | Qué extraer del mapa |
| --- | --- |
| Tema generador | Tema, problema o pregunta que da sentido al proyecto. Puede repetirse si articula varios ejes. |
| Tejido temático | Eje que agrupa los contenidos y lo vincula con los demás ejes del proyecto. |
| Referentes teóricos-prácticos | Conceptos, procedimientos, ejemplos o conexiones que se enseñarán. Usa las especificaciones y referencias que constan en las fuentes. |
| Estrategias metodológicas | Acciones de enseñanza y práctica, su orden y cómo se recogerá la evidencia observable. |
| Instrumento de medición | Nombre del instrumento que se detalla en la segunda parte. Usa el mismo nombre en ambos lugares. |

Completa la cabecera y la ficha con el proyecto, el nivel o grado, el periodo o momento cuando se haya definido, la duración, el contexto, las herramientas disponibles y los objetivos del área. Usa «Objetivos de Robótica» cuando corresponda a ese ámbito. Si el proyecto abarca varias áreas, usa una etiqueta que corresponda al alcance global y detalla cada área en la segunda parte.

## Objetivos y evaluación

- **Objetivo general y competencias.** Usa el propósito acordado del proyecto. Selecciona las competencias del mapa que se ponen en práctica en el área y descríbelas con acciones concretas.
- **Indicadores.** Expresa qué desempeño o producto se observará y, cuando sea pertinente, en qué condiciones y con qué criterio. Relaciona cada indicador con la evidencia prevista en el mapa.
- **Instrumentos de evaluación.** Para cada instrumento incluye la clase o fase de aplicación, la tarea, la evidencia y la manera de registrarla y valorarla. Explica cómo el estudiante puede usar los criterios para revisar su trabajo por su cuenta. Una lista de cotejo trae los ítems y las opciones de registro. Una escala de estimación trae sus indicadores y niveles. Si la tarjeta corresponde a una rúbrica, señala por su título la tabla completa que se usa para valorar la evidencia.
- **Rúbricas.** Usa las cuatro categorías de la plantilla. Escribe una fila por criterio y describe, en las cuatro celdas, qué cambia en la misma evidencia a medida que se alcanza el desempeño esperado. «Bueno (3)» corresponde al criterio de éxito del mapa. «Excelente (4)» agrega una mejora observable y viable. «Regular (2)» identifica logro parcial. «Necesita apoyo (1)» concreta la dificultad o el apoyo requerido. Vincula la rúbrica con una tarea o un producto previsto. Respeta los materiales, las condiciones y la autonomía acordados.

## Checkpoints de evaluación

En `curriculum-plan.html`, indica cuándo se realiza cada checkpoint, qué evidencia se recoge y en qué momento del plan se ofrece la recuperación con un nuevo intento. En Primaria, intégralo en los instrumentos de evaluación. En Bachillerato, Media General y Secundaria, menciónalo también en la columna «Instrumento de medición» del tramo correspondiente. Usa la numeración, las clases y la duración del mapa.

## Cómo rellenar la plantilla

1. Sustituye los campos `{{…}}` por el contenido del plan. Escapa el texto al insertarlo en HTML, también en los atributos. Inserta elementos `li` en los campos `lista_*`. En `criterios_y_forma_de_registro` puedes usar listas, párrafos o tablas. En el formato institucional, omite el renglón contextual si no hay datos de periodo ni de nivel que añadir.
2. Para cada conjunto de datos copia el elemento entre sus marcas de inicio y fin. Repite las filas de la matriz y los bloques por área en el formato institucional. Repite las categorías pertinentes de competencias en la página de objetivos. En las planificaciones repite las tarjetas por instrumento, las tablas por rúbrica y sus filas por criterio. Alterna el fondo de las filas con los tonos claros de la plantilla. Conserva las cabeceras de cinco columnas y sus atributos `scope`.
3. Usa la tipografía y los estilos en línea de cada plantilla. Mantén el desplazamiento horizontal de las tablas en pantallas estrechas. Completa los fragmentos en español y comprueba que se hayan resuelto todos los campos y retirado las marcas de repetición. Incluye enlaces cuando se hayan suministrado o formen parte del plan. El formato de nueve secciones del skill de verificación corresponde a los borradores y las páginas de clase.
