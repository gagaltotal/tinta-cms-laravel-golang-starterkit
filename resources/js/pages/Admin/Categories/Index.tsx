import { Folder } from 'lucide-react';
import type { ReactNode } from 'react';
import { PageHeader } from '@/components/admin/page-header';
import { TaxonomyManager, type TaxonomyItem } from '@/components/admin/taxonomy-manager';
import AdminLayout from '@/layouts/admin-layout';

function Index({ categories }: { categories: TaxonomyItem[] }) {
    return (
        <>
            <PageHeader
                title="Kategori"
                description="Kelompokkan tulisan berdasarkan topik. Satu tulisan punya satu kategori."
            />
            <TaxonomyManager
                noun="kategori"
                basePath="/admin/categories"
                withDescription
                items={categories}
                icon={<Folder />}
            />
        </>
    );
}

Index.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default Index;
