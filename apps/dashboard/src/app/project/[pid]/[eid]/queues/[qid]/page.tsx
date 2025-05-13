import QueueDetailClient from '@/components/QueueDetailComponent'

export default async function QueueDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const resolvedParams = await params

  return <QueueDetailClient queueId={resolvedParams.id} />
}
