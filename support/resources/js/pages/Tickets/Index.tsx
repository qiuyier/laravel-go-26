import { Head, Link } from '@inertiajs/react';

interface Props {
    heading: string;
    billingTeam: string;
    otherTeam: string;
    previewTicketID: string;
}

export default function Index({ heading, billingTeam, otherTeam, previewTicketID }: Props) {
    return (
        <main className="mx-auto flex min-h-screen max-w-2xl flex-col justify-center gap-5 px-6 py-12">
            <Head title={heading} />
            <h1 className="text-4xl font-semibold">{heading}</h1>
            <p className="text-gray-600">暂无工单。</p>
            <section aria-labelledby="routing-preview" className="flex flex-col gap-3 rounded-md border p-4">
                <h2 id="routing-preview" className="font-semibold">
                    工单分流预览
                </h2>
                <dl className="grid grid-cols-2 gap-2">
                    <dt>账单类</dt>
                    <dd>{billingTeam}</dd>
                    <dt>其他类型</dt>
                    <dd>{otherTeam}</dd>
                </dl>
            </section>
            <Link href={`/tickets/${encodeURIComponent(previewTicketID)}`} className="self-start underline">
                查看示例工单
            </Link>
            <Link href="/" className="self-start underline">
                返回首页
            </Link>
        </main>
    );
}
