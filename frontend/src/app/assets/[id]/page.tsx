import type { Metadata } from "next";
import { assetApi } from "@/lib/asset-api";
import AssetDetailClient from "./AssetDetailClient";

type Props = {
  params: Promise<{ id: string }>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { id } = await params;

  try {
    const asset = await assetApi.getAssetDetail(id);
    const title = `${asset.name} (${asset.code})`;
    const description = asset.description || `Tokenized asset ${asset.code} on kor-AssetForge`;

    return {
      title,
      description,
      openGraph: {
        title,
        description,
        url: `/assets/${id}`,
      },
      twitter: {
        title,
        description,
      },
    };
  } catch {
    return {
      title: "Asset",
    };
  }
}

export default function AssetDetailPage() {
  return <AssetDetailClient />;
}
