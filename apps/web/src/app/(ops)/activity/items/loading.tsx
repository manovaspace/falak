import { Skeleton } from "@manovaspace/ui";

export default function ActivityItemsLoading() {
  return (
    <div className="page space-y-4 p-4 animate-pulse">
      <div className="flex items-center gap-2 border-b border-border pb-3">
        <Skeleton className="h-8 w-16 rounded-lg" />
        <Skeleton className="h-6 w-32" />
      </div>
      <Skeleton className="h-10 w-full rounded-lg" />
      <div className="flex gap-2">
        <Skeleton className="h-8 w-24 rounded-lg" />
        <Skeleton className="h-8 w-24 rounded-lg" />
      </div>
      <div className="space-y-2">
        {Array.from({ length: 8 }).map((_, index) => (
          <Skeleton key={index} className="h-11 w-full rounded-xl" />
        ))}
      </div>
    </div>
  );
}
