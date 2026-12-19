
import { renderOffer } from "@/server/offer-document";
import { readFile } from "../../../objects";
import { getServerSession } from "../../../session";
import { getStore } from "../../../store";
import { canReadApplication, denied } from "../../../access";

async function handleGET(
  _request: Request,
  context: { params: Promise<{ id: string }> },
) {
  const params = await context.params;
  const store = getStore();
  const app = store.applications.find((a) => a.applicationId === params.id);
  if (!app || !canReadApplication(getServerSession()?.user, app))
    return denied();
  const offer = store.offers.find(
    (o) => o.offerId === app.offerId && o.applicationId === app.applicationId,
  );
  if (!offer) return denied("Нет предложения по этому отклику", 404);
  const file = offer.signedPdfSha256
    ? await readFile(store, offer.offerId)
    : new Uint8Array(await renderOffer(app, offer));
  if (!file) return denied("Подписанный файл недоступен", 503);
  return new Response(file, {
    headers: {
      "Content-Type": "application/pdf",
      "Content-Disposition":
        'attachment; filename="' + offer.offerNumber + '.pdf"',
      "Cache-Control": "private, no-store",
    },
  });
}

export const GET = handleGET;
