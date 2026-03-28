"use client";

import { RecommendResponse } from "@/types";

interface RecommendationCardProps {
  data: RecommendResponse;
}

const SETTINGS = [
  { key: "iso", label: "ISO" },
  { key: "shutter_speed", label: "Shutter Speed" },
  { key: "aperture", label: "Aperture" },
  { key: "frame_rate", label: "Frame Rate" },
  { key: "resolution", label: "Resolution" },
  { key: "color_profile", label: "Color Profile" },
  { key: "white_balance", label: "White Balance" },
] as const;

export default function RecommendationCard({ data }: RecommendationCardProps) {
  return (
    <div className="space-y-6">
      <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-3">
        {SETTINGS.map(({ key, label }) => {
          const value = data[key];
          if (!value) return null;
          return (
            <div
              key={key}
              className="rounded-lg bg-gray-800 border border-gray-700 p-4"
            >
              <p className="text-xs text-gray-400 uppercase tracking-wide mb-1">
                {label}
              </p>
              <p className="text-lg font-semibold text-white">{value}</p>
            </div>
          );
        })}
      </div>

      {data.additional_settings && (
        <div className="rounded-lg bg-gray-800 border border-gray-700 p-4">
          <p className="text-xs text-gray-400 uppercase tracking-wide mb-2">
            Additional Settings
          </p>
          <p className="text-gray-200">{data.additional_settings}</p>
        </div>
      )}

      {data.tips && (
        <div className="rounded-lg bg-gray-800 border border-gray-700 p-4">
          <p className="text-xs text-gray-400 uppercase tracking-wide mb-2">
            Tips
          </p>
          <p className="text-gray-200 whitespace-pre-line">{data.tips}</p>
        </div>
      )}

      {data.summary && (
        <div className="rounded-lg bg-blue-900/30 border border-blue-800 p-4">
          <p className="text-xs text-blue-400 uppercase tracking-wide mb-2">
            Summary
          </p>
          <p className="text-gray-200">{data.summary}</p>
        </div>
      )}
    </div>
  );
}
