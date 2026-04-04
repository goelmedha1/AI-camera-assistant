"use client";

import { HistoryEntry, RecommendResponse } from "@/types";

interface QueryHistoryProps {
  entries: HistoryEntry[];
  onSelect: (response: RecommendResponse, cameraModel: string) => void;
}

export default function QueryHistory({ entries, onSelect }: QueryHistoryProps) {
  if (entries.length === 0) return null;

  return (
    <div>
      <h2 className="text-lg font-semibold text-white mb-3">Recent Queries</h2>
      <div className="space-y-2">
        {entries.map((entry) => (
          <button
            key={entry.id}
            onClick={() => onSelect(entry.response, entry.camera_model)}
            className="w-full text-left rounded-lg bg-gray-800 border border-gray-700 hover:border-gray-600 p-3 transition-colors cursor-pointer"
          >
            <div className="flex justify-between items-start">
              <div className="min-w-0 flex-1">
                <p className="text-sm font-medium text-gray-200 truncate">
                  {entry.camera_model}
                </p>
                <p className="text-xs text-gray-400 truncate mt-0.5">
                  {entry.scene_description}
                </p>
              </div>
              <div className="text-xs text-gray-500 ml-3 shrink-0">
                {new Date(entry.created_at).toLocaleDateString()}
              </div>
            </div>
            <div className="flex gap-2 mt-2">
              <span className="text-xs bg-gray-700 text-gray-300 px-2 py-0.5 rounded">
                {entry.lighting_conditions}
              </span>
              <span className="text-xs bg-gray-700 text-gray-300 px-2 py-0.5 rounded">
                {entry.output_type}
              </span>
              <span className="text-xs bg-gray-700 text-gray-300 px-2 py-0.5 rounded">
                {entry.style}
              </span>
            </div>
          </button>
        ))}
      </div>
    </div>
  );
}
