export function GET() {
  return new Response(
    `<!doctype html>
<html lang="ru"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Swagger UI · Careeria API</title>
<link rel="stylesheet" href="/developers/assets/swagger-ui.css">
<style>body{margin:0;background:#fafafa;font:16px system-ui}nav{display:flex;flex-wrap:wrap;gap:12px 24px;padding:16px 5%;background:#10203a}nav a{color:white}#swagger-ui{overflow-x:auto}.swagger-ui .opblock-summary-path{overflow-wrap:anywhere}#notice{padding:0 5%}</style>
</head><body>
<nav><a href="/developers">← Документация Careeria</a><a href="/openapi/careeria.swagger.json" download>Скачать OpenAPI</a></nav>
<p id="notice">Загружаем справочник методов…</p>
<div id="swagger-ui"></div>
<script src="/developers/assets/swagger-ui-bundle.js"></script>
<script>
const notice=document.getElementById("notice");
if(typeof SwaggerUIBundle!=="function")notice.textContent="Не удалось загрузить Swagger UI. Обновите страницу или скачайте OpenAPI.";
else {
notice.textContent="Справочник работает в режиме чтения. Выполнить пример запроса можно на странице документации.";
const oauth = new URLSearchParams(location.search).get("section")==="oauth";
SwaggerUIBundle({url:"/openapi/careeria.swagger.json",dom_id:"#swagger-ui",validatorUrl:null,deepLinking:true,filter:oauth?"OAuth2":true,docExpansion:oauth?"list":"none",defaultModelsExpandDepth:-1,supportedSubmitMethods:[],tryItOutEnabled:false,queryConfigEnabled:false});
}
</script></body></html>`,
    {
      headers: {
        "Content-Type": "text/html; charset=utf-8",
        "Content-Security-Policy":
          "default-src 'self'; connect-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; base-uri 'none'",
      },
    },
  );
}
