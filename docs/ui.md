# Guía de interfaz

Reglas comunes para el cliente de televisión y para el futuro mando Android. La UI debe ser **sencilla, intuitiva y elegante**: la funcionalidad manda, pero sin sacrificar legibilidad ni presencia visual.

> Esta guía se aplica a todo cambio de UI. Si una pantalla necesita más información de la que cabe con comodidad, se divide, se pagina o se permite scroll; nunca se reduce el texto para encajarlo.

## Principios

1. **Una intención por pantalla.** Cada vista responde a una pregunta: qué veo, qué elijo o qué controlo.
2. **Minimalismo útil.** Se elimina todo lo que no ayude a la acción principal: adornos, métricas técnicas, avisos permanentes y contenido de relleno.
3. **Sin sugerencias invasivas.** No hay recomendaciones algorítmicas, «quizá te guste» ni carruseles promocionales. «Continuar viendo» y «Añadidos recientemente» son estado de la biblioteca, no publicidad.
4. **Jerarquía clara.** Título → contenido → metadatos. Una sola acción primaria por contexto; el resto son secundarias o terciarias.
5. **Consistencia.** Mismos componentes, espaciados, radios, colores y patrones de foco en todas las pantallas.
6. **Elegancia sobria.** Fondo oscuro, un acento cálido, imágenes como apoyo y transiciones suaves. Nada de efectos llamativos.

## Tipografía

La lectura en un televisor se hace a distancia y el móvil se usa con una mano. El texto debe ser **algo más grande de lo habitual**.

### Cliente de TV

- Base del documento: **18 px**.
- Texto principal: **17–20 px**.
- Texto secundario: **15–16 px**.
- Etiquetas y metadatos: **13,5 px mínimo**.
- Títulos de pantalla: **30–40 px**; héroe: **48–56 px**.
- Interlineado cómodo: **1,4–1,6** en párrafos y **1,1–1,2** en titulares.
- Longitud de línea recomendada: **60–75 caracteres**.
- Mayúsculas solo en etiquetas cortas, nunca en párrafos.

### Mando Android

- Base: **17 px**.
- Texto principal: **16–18 px**.
- Secundario: **14–15 px**.
- Mínimo absoluto: **13 px**.
- Títulos de pantalla: **24–32 px**.
- Zonas táctiles de al menos **48 × 48 dp**.

### Reglas

- No usar tamaños menores para «hacer que quepa»: se cambia el layout.
- No mezclar más de dos pesos por pantalla salvo énfasis puntual.
- Números y tiempos con cifras tabulares cuando cambien en vivo.
- Evitar párrafos largos; si la sinopsis es extensa, limitar a 2–3 líneas en listados y mostrar el resto en la ficha.

## Densidad y layout

- **Se prefiere scroll o paginación antes que comprimir.** Si una rejilla necesita 8 columnas para entrar, se reducen columnas y se permite scroll vertical.
- Máximo recomendado en TV a 1080p: **6 columnas** de carátulas y **1–2 filas visibles** antes del scroll.
- Separación generosa: 16–24 px entre tarjetas, 24–40 px entre secciones.
- Márgenes laterales mínimos de 32 px en TV y área segura del 5 %.
- Una pantalla no debe mostrar más de **3 bloques de contenido** simultáneos sin scroll.
- La información técnica (códecs, pistas, rutas, IDs) va en segundo plano o en Ajustes, no en la portada.
- Los formularios y ajustes avanzados se agrupan por secciones y se leen con scroll; no se aprietan en columnas diminutas.

## Color y contraste

- Fondo oscuro neutro; un único color de acento (`gold`).
- Texto principal con contraste alto; secundario atenuado pero nunca por debajo de un contraste legible.
- El color no es el único indicador de estado: acompañar con texto o icono.
- El foco debe ser siempre visible: anillo de acento de 3–4 px y ligera elevación.
- Evitar degradados y sombras decorativas que compitan con las carátulas.

## Navegación y foco

- Navegación con flechas, `Enter`, `Escape`/`Backspace` y `Home`.
- El foco se mueve de forma espacial y predecible; nunca se queda atrapado.
- Al cambiar de pantalla, el foco va al primer elemento relevante, no al encabezado.
- Los elementos fuera de pantalla se hacen visibles con scroll al recibir foco.
- El mando replica exactamente las acciones `nav.*`; no crea un modelo de navegación distinto.
- La acción «atrás» siempre vuelve al contexto anterior y, si no existe, al inicio.

## Contenido y microcopy

- Todo el texto visible en español, directo y sin jerga técnica.
- Títulos sin duplicar el nombre del medio en la misma tarjeta.
- No mostrar mensajes de marketing ni instrucciones largas de forma permanente.
- Los estados vacíos explican qué falta y cuál es la siguiente acción.
- Los errores dicen qué pasó y qué puede hacer el usuario; no solo un código.
- Los placeholders deben ser honestos: si no hay carátula o sinopsis, se indica visualmente sin inventar contenido.

## Componentes

- **Tarjetas:** carátula, título y como máximo un metadato relevante. El progreso se muestra como barra fina.
- **Botones:** una primaria por contexto; secundarias con fondo tenue. Altura mínima 48 px en TV y 48 dp en móvil.
- **Filas de episodios:** número, título, duración y progreso; acciones separadas y claras.
- **Ajustes:** formularios en una sola columna, etiquetas encima del campo y ayudas breves.
- **Diálogos:** reservados para decisiones destructivas o bloqueantes; no para información que puede ir en la pantalla.
- **Carga:** skeletons o indicador centrado; evitar saltos de layout.
- **Animaciones:** 150–300 ms, solo para dar continuidad. Respetar la reducción de movimiento si se implementa.

## Qué evitar

- Rejillas de 8–10 columnas con texto de 12 px.
- Mostrar sinopsis, reparto, códecs, rutas y pistas a la vez en la portada.
- Carruseles automáticos o contenido recomendado por algoritmo.
- Banners permanentes, avisos de versión o depuración en la pantalla principal.
- Texto gris claro sobre fondo oscuro con contraste insuficiente.
- Controles que solo aparecen al pasar el ratón.
- Duplicar información entre cabecera, hero y tarjetas.

## Checklist antes de fusionar un cambio de UI

- [ ] ¿Cuál es la única acción principal de la pantalla?
- [ ] ¿Se puede leer a 2–3 metros en un televisor de 1080p?
- [ ] ¿Hay algún texto por debajo de 13,5 px en TV o 13 px en móvil?
- [ ] ¿Se está comprimiendo contenido en vez de permitir scroll o paginación?
- [ ] ¿Sobran metadatos, avisos o elementos decorativos?
- [ ] ¿El foco es visible y la navegación con d-pad es predecible?
- [ ] ¿El estado vacío y el error indican qué hacer?
- [ ] ¿Se mantiene el mismo lenguaje visual que el resto de pantallas?
