import os
import sys

from environment import ROOT, read


def main():
    settings = read(ROOT / ".env")
    port = str(int(settings.get("WEB_PORT", "3000")))
    os.environ.update(
        WEB_PORT=port,
        MAILPIT_HTTP_PUBLISHED_PORT=settings.get("MAILPIT_HTTP_PUBLISHED_PORT", "8025"),
    )
    if sys.argv[1:] == ["test"]:
        os.execvp("node", ["node", "web/tests/site.cjs"])

    os.environ.update(
        API_GATEWAY_URL="http://127.0.0.1:" + settings["GATEWAY_HTTP_PUBLISHED_PORT"],
        BFF_SESSION_SECRET=settings["BFF_SESSION_SECRET"],
        BFF_SECURE_COOKIES="false",
        LOCAL_OPENFGA_URL="http://127.0.0.1:" + settings["OPENFGA_HTTP_PUBLISHED_PORT"],
        OPENFGA_STORE_ID=settings["OPENFGA_STORE_ID"],
        OPENFGA_AUTHORIZATION_MODEL_ID=settings["OPENFGA_AUTHORIZATION_MODEL_ID"],
        OAUTH_CLIENT_ID="careeria-web-" + port,
        OAUTH_REDIRECT_URI=f"http://localhost:{port}/api/bff/auth/callback",
    )
    os.chdir(ROOT / "web")
    os.execvp("node", ["node", "node_modules/next/dist/bin/next", "dev", "-H", "127.0.0.1", "-p", port])


if __name__ == "__main__":
    main()
