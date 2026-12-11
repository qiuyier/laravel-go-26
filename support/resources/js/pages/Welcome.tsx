import { Head, Link } from '@inertiajs/react';

interface Props {
    laravelVersion: string;
}

export default function Welcome({ laravelVersion }: Props) {
    return (
        <main className="mx-auto flex min-h-screen max-w-2xl flex-col justify-center gap-5 px-6 py-12">
            <Head title="Support" />
            <h1 className="text-4xl font-semibold">Support 工单系统</h1>
            <p className="text-gray-600">Laravel Go {laravelVersion}</p>
            <Link
                href="/tickets"
                className="self-start rounded-md bg-gray-900 px-4 py-2 font-medium text-white hover:bg-gray-700"
            >
                查看工单
            </Link>
        </main>
    );
}
