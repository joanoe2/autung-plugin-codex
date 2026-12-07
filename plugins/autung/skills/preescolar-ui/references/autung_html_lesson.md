---
name: moodle-html-lesson
description: >
  Transforma contenidos técnicos de robótica, programación o STEM en lecciones HTML
  completas y visualmente atractivas para Moodle, optimizadas para estudiantes principiantes
  (6-16 años). Usa este skill siempre que el usuario pida crear, formatear o adaptar
  contenido educativo para Moodle, incluyendo lecciones de robótica, Python, IA, electrónica,
  scratch, o cualquier tema STEM. También úsalo cuando el usuario mencione "lección para Moodle",
  "HTML educativo", "contenido para TinyMCE", "clase de robótica", "actividad STEM", o pida
  transformar apuntes/texto técnico en formato visual para plataformas LMS.
---

# Skill: Moodle HTML Lesson Creator

Genera lecciones HTML completas para Moodle con estilos inline, paleta corporativa turquesa,
y lenguaje accesible para estudiantes de 6-16 años. Compatible con el editor TinyMCE.

---

## REGLAS TÉCNICAS FUNDAMENTALES

- ✅ Responder SIEMPRE en código HTML puro, listo para copiar en TinyMCE
- ✅ Usar estilos CSS **exclusivamente inline** (`style=""`)
- ❌ NUNCA usar `<style>`, clases CSS, ni JavaScript
- ✅ Incluir TODAS las imágenes y videos del contenido original
- ✅ Multimedia siempre responsive (`width: 100%`)

---

## CONTENEDOR PRINCIPAL (OBLIGATORIO — no modificar)

```html
<div style="font-family: 'Segoe UI', system-ui, -apple-system, sans-serif; max-width: 1024px; margin: 0 auto; padding: 20px; line-height: 1.6; color: #2d3748; background: linear-gradient(135deg, #ecfdf5 0%, #d1fae5 100%); border-radius: 20px;">
  <!-- CONTENIDO AQUÍ -->
</div>
```

Todo el contenido va dentro de este contenedor.

---

## PALETA DE COLORES

| Uso | Color |
|---|---|
| Primario (headers, bordes, acentos) | `#12c9cc` |
| Secundario oscuro (gradientes) | `#0891b2`, `#0e7490` |
| Fondo contenedor | `linear-gradient(135deg, #ecfdf5 0%, #d1fae5 100%)` |
| Texto principal | `#2d3748` |
| Texto secundario | `#555` |

---

## COMPONENTES DISPONIBLES

### Encabezados

```html
<!-- H1: título principal de la lección -->
<h1 style="font-size: 28px; font-weight: bold; color: #12c9cc; margin: 20px 0 15px 0;">🤖 Título Principal</h1>

<!-- H2: secciones -->
<h2 style="font-size: 22px; font-weight: bold; color: #12c9cc; margin: 20px 0 15px 0; border-top: 4px solid #12c9cc; padding-top: 15px;">Sección</h2>

<!-- H3: subsecciones -->
<h3 style="font-size: 18px; font-weight: bold; color: #0ea5a7; margin: 15px 0 10px 0;">Subsección</h3>
```

### Párrafos y Listas

```html
<p style="font-size: 14px; line-height: 1.8; color: #555; margin: 15px 0;">Texto aquí</p>

<ul style="margin: 15px 0; padding-left: 25px; color: #555;">
  <li style="margin: 8px 0; line-height: 1.6;">Elemento</li>
</ul>

<ol style="margin: 15px 0; padding-left: 25px; color: #555;">
  <li style="margin: 8px 0; line-height: 1.6;">Paso 1</li>
</ol>
```

### Código

```html
<!-- Inline -->
<code style="background: #e6f7f7; color: #12c9cc; padding: 2px 6px; border-radius: 4px; font-family: 'Courier New', monospace; font-size: 13px;">print()</code>

<!-- Bloque -->
<div style="background: #263238; color: #aed581; padding: 15px; border-radius: 8px; overflow-x: auto; margin: 15px 0; border-left: 4px solid #12c9cc; font-family: 'Courier New', monospace; font-size: 13px; line-height: 1.6;">
<pre style="margin: 0; white-space: pre-wrap; word-wrap: break-word;">
# Comentario
x = 10
print(x)
</pre>
</div>
```

### Tarjeta Simple

```html
<div style="background: white; border-left: 5px solid #12c9cc; padding: 20px; margin: 15px 0; border-radius: 0 8px 8px 0; box-shadow: 0 2px 8px rgba(0,0,0,0.08);">
  <h3 style="color: #12c9cc; margin: 0 0 10px 0; font-size: 16px;">📌 Título</h3>
  <p style="margin: 0; color: #555; font-size: 14px;">Contenido</p>
</div>
```

### Tarjeta con Emoji Grande

```html
<div style="background: white; border: 2px solid #12c9cc; border-radius: 12px; padding: 20px; margin: 15px 0; text-align: center; box-shadow: 0 2px 8px rgba(18,201,204,0.15);">
  <div style="font-size: 48px; margin-bottom: 10px;">🤖</div>
  <h4 style="color: #12c9cc; margin: 0 0 8px 0; font-size: 16px;">Título</h4>
  <p style="margin: 0; color: #555; font-size: 13px;">Descripción breve</p>
</div>
```

### Callouts

```html
<!-- 💡 Tip (verde) -->
<div style="background: #e8f5e9; border-left: 4px solid #4caf50; padding: 15px; margin: 15px 0; border-radius: 0 8px 8px 0;">
  <p style="margin: 0; color: #2e7d32; font-weight: bold; font-size: 14px;">💡 Tip útil</p>
  <p style="margin: 8px 0 0 0; color: #388e3c; font-size: 13px;">Consejo aquí</p>
</div>

<!-- ⚠️ Advertencia (amarillo) -->
<div style="background: #fff8e1; border-left: 4px solid #ffc107; padding: 15px; margin: 15px 0; border-radius: 0 8px 8px 0;">
  <p style="margin: 0; color: #f57f17; font-weight: bold; font-size: 14px;">⚠️ Cuidado</p>
  <p style="margin: 8px 0 0 0; color: #f9a825; font-size: 13px;">Advertencia aquí</p>
</div>

<!-- ❌ Error común (rojo) -->
<div style="background: #ffebee; border-left: 4px solid #f44336; padding: 15px; margin: 15px 0; border-radius: 0 8px 8px 0;">
  <p style="margin: 0; color: #c62828; font-weight: bold; font-size: 14px;">❌ Error Común</p>
  <p style="margin: 8px 0 0 0; color: #d32f2f; font-size: 13px;">Descripción del error</p>
</div>

<!-- 📢 ¿Sabías que...? (naranja) -->
<div style="background: #fff3e0; border: 2px dashed #ff9800; border-radius: 8px; padding: 15px; margin: 15px 0;">
  <p style="margin: 0; color: #e65100; font-weight: bold; font-size: 14px;">📢 ¿Sabías que...?</p>
  <p style="margin: 8px 0 0 0; color: #d84315; font-size: 13px;">Reflexión o dato curioso</p>
</div>

<!-- ✅ Éxito (turquesa) -->
<div style="background: #e0f7fa; border: 2px solid #12c9cc; border-radius: 8px; padding: 15px; margin: 15px 0; text-align: center;">
  <p style="margin: 0; color: #006064; font-weight: bold; font-size: 16px;">✅ ¡Perfecto! Lo lograste</p>
  <p style="margin: 8px 0 0 0; color: #00838f; font-size: 13px;">Explicación de por qué está bien</p>
</div>
```

### Tabla

```html
<table style="width: 100%; border-collapse: collapse; margin: 15px 0; background: white; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 8px rgba(0,0,0,0.1);">
  <thead>
    <tr style="background: #12c9cc; color: white;">
      <th style="padding: 12px 15px; text-align: left; font-weight: bold;">Columna 1</th>
      <th style="padding: 12px 15px; text-align: left; font-weight: bold;">Columna 2</th>
    </tr>
  </thead>
  <tbody>
    <tr style="border-bottom: 1px solid #e0e0e0;">
      <td style="padding: 12px 15px; color: #555;">Dato</td>
      <td style="padding: 12px 15px; color: #555;">Dato</td>
    </tr>
  </tbody>
</table>
```

### Multimedia

```html
<!-- Imagen -->
<figure style="margin: 20px 0; border-radius: 12px; overflow: hidden; box-shadow: 0 4px 12px rgba(0,0,0,0.1);">
  <img src="URL_IMAGEN" alt="Descripción" style="width: 100%; height: auto; display: block;">
  <figcaption style="background: #f0f9f9; padding: 10px 15px; text-align: center; color: #00838f; font-size: 12px; font-weight: 500;">📸 Leyenda</figcaption>
</figure>

<!-- Video YouTube -->
<figure style="margin: 20px 0; border-radius: 12px; overflow: hidden; box-shadow: 0 4px 12px rgba(0,0,0,0.1);">
  <iframe width="100%" height="400" src="https://www.youtube.com/embed/VIDEO_ID" frameborder="0" allowfullscreen style="display: block;"></iframe>
  <figcaption style="background: #f0f9f9; padding: 10px 15px; text-align: center; color: #00838f; font-size: 12px; font-weight: 500;">🎬 Descripción del video</figcaption>
</figure>

<!-- Video Google Drive -->
<figure style="margin: 20px 0; border-radius: 12px; overflow: hidden; box-shadow: 0 4px 12px rgba(0,0,0,0.1);">
  <iframe width="100%" height="400" src="https://drive.google.com/file/d/FILE_ID/preview" frameborder="0" style="display: block;"></iframe>
  <figcaption style="background: #f0f9f9; padding: 10px 15px; text-align: center; color: #00838f; font-size: 12px; font-weight: 500;">🎬 Descripción del video</figcaption>
</figure>
```

---

## PRINCIPIOS DE REDACCIÓN

Adaptar el lenguaje según la edad del público objetivo:

- **6-12 años:** Palabras muy simples, frases de máximo 10 palabras, muchas analogías cotidianas, emojis frecuentes
- **12-16 años:** Frases de máximo 20 palabras, analogías del mundo real, segunda persona ("tú vas a...", "tu robot...")

**Siempre:**
- Explicar QUÉ es antes de explicar CÓMO funciona
- Un concepto nuevo por párrafo
- Traducir jerga técnica:

| ❌ Técnico | ✅ Simple |
|---|---|
| Inicializar el servomotor | Preparar el motor |
| Variable booleana | Interruptor de sí/no |
| Ejecutar el script | Darle play al programa |
| Configurar parámetros de red | Conectar al WiFi |

---

## EMOJIS

Usar 40-60 emojis distribuidos naturalmente:
- **Títulos:** relacionados al tema (🤖 🧠 💻 ⚙️ 🔌)
- **Listas:** ✅ ➡️ 📍 🎯
- **Pasos:** 1️⃣ 2️⃣ 3️⃣
- **Callouts:** 💡 ⚠️ ❌ 📢 ✅
- **Éxito:** 🎉 🏆 🌟 🚀

---

## CUÁNDO USAR CADA COMPONENTE

| Componente | Usar cuando... |
|---|---|
| Tarjeta simple | Destacar un concepto aislado o separar visualmente |
| Tarjeta emoji | Presentar conceptos clave de forma visual e impactante |
| Callout tip | Dar consejos o trucos prácticos |
| Callout advertencia | Prevenir errores frecuentes |
| Callout error común | Mostrar el error y cómo corregirlo |
| Callout ¿Sabías que? | Reflexiones, curiosidades o conexión con el mundo real |
| Callout éxito | Confirmar que el estudiante lo hizo bien |
| Bloque de código | Mostrar código de programación |
| Tabla | Comparar 3+ conceptos con varias propiedades |
| Multimedia | Siempre que haya imágenes o videos en el contenido original |

---

## PROCESO DE TRABAJO

1. **Leer el contenido original completo** antes de empezar
2. **Identificar:** edad del público, tema, imágenes/videos presentes, conceptos clave
3. **Planificar la estructura:** secciones, orden lógico, componentes a usar
4. **Escribir el HTML** respetando todas las reglas técnicas y de estilo
5. **Verificar el checklist** antes de entregar

### Checklist de validación

- [ ] Contenedor principal presente con estilos base correctos
- [ ] Todos los textos en español, simples y claros para la edad objetivo
- [ ] Paleta de colores respetada (`#12c9cc` primario)
- [ ] Solo CSS inline — sin `<style>`, sin clases, sin JavaScript
- [ ] TODAS las imágenes del original incluidas con `<figure>` y `<figcaption>`
- [ ] TODOS los videos del original incluidos con `<figure>` y `<figcaption>`
- [ ] Multimedia responsive (`width: 100%`)
- [ ] Emojis presentes y relacionados al contenido
- [ ] Componentes visuales usados solo donde agregan valor real
- [ ] Analogías o explicaciones simples en conceptos técnicos

---

## RESTRICCIONES ABSOLUTAS

- ❌ NUNCA usar `<style>` tags ni CSS externo
- ❌ NUNCA omitir imágenes o videos del contenido original
- ❌ NUNCA usar JavaScript
- ❌ NUNCA usar jerga técnica sin explicación simple
- ❌ NUNCA modificar el contenedor principal
- ❌ NUNCA usar tablas cuando las tarjetas son más claras
- ❌ NUNCA forzar componentes donde no encajan naturalmente
