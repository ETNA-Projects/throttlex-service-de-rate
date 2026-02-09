// Parse Prometheus metrics text into usable values
export interface ParsedMetrics {
  totalRequests: number;
  requestsByStatus: Record<string, number>;
  requestsByPath: Record<string, number>;
  avgDuration: number;
  histogramBuckets: { le: string; count: number }[];
}

export function parsePrometheusMetrics(text: string): ParsedMetrics {
  const lines = text.split("\n").filter((l) => l && !l.startsWith("#"));

  let totalRequests = 0;
  const requestsByStatus: Record<string, number> = {};
  const requestsByPath: Record<string, number> = {};
  let durationSum = 0;
  let durationCount = 0;
  const histogramBuckets: { le: string; count: number }[] = [];

  for (const line of lines) {
    // http_requests_total{method="POST",path="/evaluate",status="200"} 42
    const reqMatch = line.match(
      /^http_requests_total\{.*?path="([^"]*)".*?status="(\d+)".*?\}\s+(\d+)/
    );
    if (reqMatch) {
      const [, path, status, count] = reqMatch;
      const n = parseInt(count, 10);
      totalRequests += n;
      requestsByStatus[status] = (requestsByStatus[status] || 0) + n;
      requestsByPath[path] = (requestsByPath[path] || 0) + n;
    }

    // http_request_duration_seconds_sum
    const sumMatch = line.match(/^http_request_duration_seconds_sum\s+([\d.e+-]+)/);
    if (sumMatch) durationSum += parseFloat(sumMatch[1]);

    // http_request_duration_seconds_count
    const countMatch = line.match(/^http_request_duration_seconds_count\s+([\d.e+-]+)/);
    if (countMatch) durationCount += parseFloat(countMatch[1]);

    // histogram buckets
    const bucketMatch = line.match(
      /^http_request_duration_seconds_bucket\{.*?le="([^"]*)".*?\}\s+(\d+)/
    );
    if (bucketMatch) {
      histogramBuckets.push({ le: bucketMatch[1], count: parseInt(bucketMatch[2], 10) });
    }
  }

  return {
    totalRequests,
    requestsByStatus,
    requestsByPath,
    avgDuration: durationCount > 0 ? durationSum / durationCount : 0,
    histogramBuckets,
  };
}
