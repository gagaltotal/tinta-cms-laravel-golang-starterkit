import { Tags } from 'lucide-react';
import type { ReactNode } from 'react';
import { PageHeader } from '@/components/admin/page-header';
import { TaxonomyManager, type TaxonomyItem } from '@/components/admin/taxonomy-manager';
import AdminLayout from '@/layouts/admin-layout';

function Index({ tags }: { tags: TaxonomyItem[] }) {
    return (
        <>
            <PageHeader
                title="Tag"
                description="Label bebas untuk menghubungkan tulisan. Satu tulisan boleh punya banyak tag."
            />
            <TaxonomyManager noun="tag" basePath="/admin/tags" withDescription={false} items={tags} icon={<Tags />} />
        </>
    );
}

Index.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default Index;
