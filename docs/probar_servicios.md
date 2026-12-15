# Cómo probar los servicios web (Windows PowerShell)

1. En una terminal, dentro del proyecto, inicia el servidor:
   ```
   go run . web
   ```
   Debe aparecer `Servicios web en http://localhost:8080`. Déjala abierta.

2. Abre **otra** terminal de PowerShell y pega esta función (una sola vez):
   ```powershell
   function Llamar($metodo, $ruta, $cuerpo) {
     try {
       if ($cuerpo) {
         Invoke-RestMethod -Method $metodo -Uri "http://localhost:8080$ruta" `
           -ContentType "application/json; charset=utf-8" `
           -Body ([Text.Encoding]::UTF8.GetBytes($cuerpo))
       } else {
         Invoke-RestMethod -Method $metodo -Uri "http://localhost:8080$ruta"
       }
     } catch { $_.ErrorDetails.Message }
   }
   ```

3. Prueba los servicios en este orden (el servidor ya trae 2 libros de ejemplo):
   ```powershell
   Llamar GET /libros
   Llamar POST /libros '{"titulo":"Dune","autor":"Herbert","genero":"Ficción","precio":15}'
   Llamar GET /libros/3
   Llamar PUT /libros/3/precio '{"precio":18.5}'
   Llamar GET "/libros/buscar?genero=Novela&max=20"
   Llamar POST /usuarios '{"nombre":"Edward","correo":"ed@mail.com"}'
   Llamar GET /usuarios/1
   Llamar POST /biblioteca '{"usuario_id":1,"libro_id":1}'
   Llamar GET /usuarios/1/biblioteca
   Llamar POST /resenas '{"usuario_id":1,"libro_id":1,"calificacion":5,"comentario":"Excelente"}'
   Llamar GET /libros/1/promedio
   Llamar POST /lectura '{"usuario_id":1,"libro_id":1,"total_paginas":200,"pagina_actual":50}'
   Llamar GET /reportes/generos
   Llamar DELETE /libros/3
   ```

4. Pruebas de error (para mostrar el manejo de errores en el video):
   ```powershell
   Llamar POST /libros '{"titulo":"X","autor":"Y","precio":-5}'          # 400 dato inválido
   Llamar POST /usuarios '{"nombre":"Otro","correo":"ed@mail.com"}'     # 409 duplicado
   Llamar GET /libros/99                                                 # 404 no encontrado
   Llamar POST /resenas '{"usuario_id":1,"libro_id":2,"calificacion":5,"comentario":"x"}'  # 403 no adquirió el libro
   ```

5. Para detener el servidor: **Ctrl + C** en la primera terminal.
