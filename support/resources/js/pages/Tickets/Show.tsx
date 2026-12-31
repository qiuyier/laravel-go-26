import { Head, Link } from '@inertiajs/react';

interface Props {
    ticket: {
        id: string;
        title: string;
    };
}

export default function Show({ ticket }: Props) {
    return (
        <main className="mx-auto flex min-h-screen max-w-2xl flex-col justify-center gap-5 px-6 py-12">
            <Head title={ticket.title} />
            <h1 className="text-4xl font-semibold">{ticket.title}</h1>
            <p className="text-gray-600">工单编号 {ticket.id}</p>
            <Link href="/tickets" className="self-start underline">
                返回工单列表
            </Link>
        </main>
    );
}
