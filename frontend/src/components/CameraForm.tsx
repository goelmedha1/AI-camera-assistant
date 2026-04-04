"use client";

import { useState } from "react";
import { RecommendRequest, Camera } from "@/types";

const LIGHTING_OPTIONS = [
  "sunny",
  "cloudy",
  "overcast",
  "golden hour",
  "blue hour",
  "indoor - natural light",
  "indoor - artificial light",
  "night",
  "low light",
];

const STYLE_OPTIONS = [
  "cinematic",
  "documentary",
  "vlog",
  "action / sports",
  "portrait",
  "landscape",
  "street",
  "timelapse",
  "slow motion",
];

interface CameraFormProps {
  onSubmit: (request: RecommendRequest) => void;
  isLoading: boolean;
  cameras: Camera[];
}

export default function CameraForm({ onSubmit, isLoading, cameras }: CameraFormProps) {
  const [cameraModel, setCameraModel] = useState("");
  const [customCamera, setCustomCamera] = useState(false);
  const [sceneDescription, setSceneDescription] = useState("");
  const [lightingConditions, setLightingConditions] = useState("sunny");
  const [outputType, setOutputType] = useState<"photo" | "video">("video");
  const [style, setStyle] = useState("cinematic");

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    onSubmit({
      camera_model: cameraModel,
      scene_description: sceneDescription,
      lighting_conditions: lightingConditions,
      output_type: outputType,
      style,
    });
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-5">
      <div>
        <label htmlFor="camera" className="block text-sm font-medium text-gray-300 mb-1">
          Camera Model
        </label>
        {customCamera ? (
          <div className="flex gap-2">
            <input
              id="camera"
              type="text"
              required
              placeholder="Enter camera model name"
              value={cameraModel}
              onChange={(e) => setCameraModel(e.target.value)}
              className="flex-1 rounded-lg bg-gray-800 border border-gray-700 px-4 py-2.5 text-gray-100 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
            <button
              type="button"
              onClick={() => { setCustomCamera(false); setCameraModel(""); }}
              className="rounded-lg bg-gray-700 hover:bg-gray-600 px-3 py-2.5 text-sm text-gray-300 transition-colors"
            >
              Back
            </button>
          </div>
        ) : (
          <select
            id="camera"
            required
            value={cameraModel}
            onChange={(e) => {
              if (e.target.value === "__other__") {
                setCustomCamera(true);
                setCameraModel("");
              } else {
                setCameraModel(e.target.value);
              }
            }}
            className="w-full rounded-lg bg-gray-800 border border-gray-700 px-4 py-2.5 text-gray-100 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          >
            <option value="" disabled>Select a camera...</option>
            {cameras.map((c) => (
              <option key={c.id} value={c.name}>{c.name}</option>
            ))}
            <option value="__other__">Other...</option>
          </select>
        )}
      </div>

      <div>
        <label htmlFor="scene" className="block text-sm font-medium text-gray-300 mb-1">
          Scene Description
        </label>
        <textarea
          id="scene"
          required
          rows={3}
          placeholder="Describe what you want to capture... e.g. Dog playing on the beach near water, lots of movement"
          value={sceneDescription}
          onChange={(e) => setSceneDescription(e.target.value)}
          className="w-full rounded-lg bg-gray-800 border border-gray-700 px-4 py-2.5 text-gray-100 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent resize-none"
        />
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div>
          <label htmlFor="lighting" className="block text-sm font-medium text-gray-300 mb-1">
            Lighting
          </label>
          <select
            id="lighting"
            value={lightingConditions}
            onChange={(e) => setLightingConditions(e.target.value)}
            className="w-full rounded-lg bg-gray-800 border border-gray-700 px-4 py-2.5 text-gray-100 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          >
            {LIGHTING_OPTIONS.map((opt) => (
              <option key={opt} value={opt}>
                {opt.charAt(0).toUpperCase() + opt.slice(1)}
              </option>
            ))}
          </select>
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-300 mb-1">
            Output Type
          </label>
          <div className="flex gap-4 mt-2">
            {(["video", "photo"] as const).map((type) => (
              <label key={type} className="flex items-center gap-2 cursor-pointer">
                <input
                  type="radio"
                  name="outputType"
                  value={type}
                  checked={outputType === type}
                  onChange={(e) => setOutputType(e.target.value as "photo" | "video")}
                  className="accent-blue-500"
                />
                <span className="text-gray-300 capitalize">{type}</span>
              </label>
            ))}
          </div>
        </div>

        <div>
          <label htmlFor="style" className="block text-sm font-medium text-gray-300 mb-1">
            Style
          </label>
          <select
            id="style"
            value={style}
            onChange={(e) => setStyle(e.target.value)}
            className="w-full rounded-lg bg-gray-800 border border-gray-700 px-4 py-2.5 text-gray-100 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          >
            {STYLE_OPTIONS.map((opt) => (
              <option key={opt} value={opt}>
                {opt.charAt(0).toUpperCase() + opt.slice(1)}
              </option>
            ))}
          </select>
        </div>
      </div>

      <button
        type="submit"
        disabled={isLoading}
        className="w-full rounded-lg bg-blue-600 hover:bg-blue-500 disabled:bg-gray-700 disabled:text-gray-500 px-6 py-3 font-medium text-white transition-colors cursor-pointer disabled:cursor-not-allowed"
      >
        {isLoading ? "Getting Recommendations..." : "Get Recommendations"}
      </button>
    </form>
  );
}
