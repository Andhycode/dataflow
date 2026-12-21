import { Link } from 'react-router-dom';

export function NotFoundPage() {
  return (
    <section className="mx-auto flex max-w-md flex-1 flex-col items-center justify-center py-16 text-center">
      <p className="text-sm font-semibold uppercase tracking-[0.2em] text-cyan-300">404</p>
      <h1 className="mt-3 text-2xl font-bold text-white">Halaman tidak ditemukan</h1>
      <p className="mt-2 text-sm leading-6 text-slate-400">
        Rute yang kamu buka belum tersedia di fondasi frontend ini.
      </p>
      <Link
        to="/"
        className="mt-6 rounded-lg bg-cyan-400 px-4 py-2 text-sm font-semibold text-slate-950 transition hover:bg-cyan-300"
      >
        Kembali ke beranda
      </Link>
    </section>
  );
}
