import { Head, Link } from '@inertiajs/react';

interface Props {
    heading: string;
}

export default function Index({ heading }: Props) {
    return (
        <main className="mx-auto flex min-h-screen max-w-2xl flex-col justify-center gap-5 px-6 py-12">
            <Head title={heading} />
            <h1 className="text-4xl font-semibold">{heading}</h1>
            <p className="text-gray-600">暂无工单。</p>
            <Link href="/" className="self-start underline">
                返回首页
            </Link>
        </main>
    );
}
