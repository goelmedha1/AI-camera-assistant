"use client";

import { useState, useEffect } from "react";
import Image from "next/image";
import CameraForm from "@/components/CameraForm";
import RecommendationCard from "@/components/RecommendationCard";
import QueryHistory from "@/components/QueryHistory";
import { getRecommendation, getCameras, getHistory } from "@/lib/api";
import { RecommendRequest, RecommendResponse, Camera, HistoryEntry } from "@/types";

export default function Home() {
  const [result, setResult] = useState<RecommendResponse | null>(null);
  const [cameraName, setCameraName] = useState<string>("");
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [cameras, setCameras] = useState<Camera[]>([]);
  const [history, setHistory] = useState<HistoryEntry[]>([]);

  useEffect(() => {
    getCameras().then(setCameras);
    getHistory().then(setHistory);
  }, []);

  async function handleSubmit(request: RecommendRequest) {
    setIsLoading(true);
    setError(null);
    setResult(null);
    setCameraName(request.camera_model);

    try {
      const data = await getRecommendation(request);
      setResult(data);
      // Refresh history after a new query
      getHistory().then(setHistory);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setIsLoading(false);
    }
  }

  return (
    <main className="max-w-3xl mx-auto px-4 py-12">
      <div className="mb-10 text-center flex flex-col items-center">
        <Image src="/logo.png" alt="AI Camera Assistant" width={72} height={72} />
        <h1 className="text-3xl font-bold text-white mb-2 mt-3">
          AI Camera Assistant
        </h1>
        <p className="text-gray-400">
          Get optimal camera settings for any scene. Enter your camera and
          describe the shot.
        </p>
      </div>

      <div className="rounded-xl bg-gray-900 border border-gray-800 p-6 mb-8">
        <CameraForm onSubmit={handleSubmit} isLoading={isLoading} cameras={cameras} />
      </div>

      {isLoading && (
        <div className="text-center py-12">
          <div className="inline-block h-8 w-8 animate-spin rounded-full border-4 border-gray-600 border-t-blue-500" />
          <p className="mt-4 text-gray-400">Analyzing your scene...</p>
        </div>
      )}

      {error && (
        <div className="rounded-xl bg-red-900/20 border border-red-800 p-4 mb-8">
          <p className="text-red-400">{error}</p>
        </div>
      )}

      {result && (
        <div className="rounded-xl bg-gray-900 border border-gray-800 p-6 mb-8">
          {cameraName && (
            <p className="text-sm text-gray-400 mb-1">{cameraName}</p>
          )}
          <h2 className="text-xl font-semibold text-white mb-4">
            Recommended Settings
          </h2>
          <RecommendationCard data={result} />
        </div>
      )}

      <div className="rounded-xl bg-gray-900 border border-gray-800 p-6">
        <QueryHistory entries={history} onSelect={(response, camera) => {
          setResult(response);
          setCameraName(camera);
        }} />
      </div>
    </main>
  );
}
