import './home.css';

import { ArrowRight, BookOpen } from 'lucide-react';
import { Link } from 'react-router';

import { Features } from './Features';
import { Gallery } from './Gallery';
import { ShowcaseFrame } from './ShowcaseFrame';
import { Snippets } from './Snippets';

export default function Home({ description }: { description: string }) {
  return (
    <div className="cogo-document">
      <header className="cogo-intro">
        <BookOpen aria-hidden size={36} strokeWidth={1.5} />
        <h1 data-pagefind-meta="title">Cogo</h1>
        <p data-pagefind-meta="description">{description}</p>
        <code className="cogo-install">go get github.com/JerichoDing/cogo</code>
        <nav aria-label="Project resources">
          <Link to="/getting-started">Getting started <ArrowRight size={15} /></Link>
          <a href="https://github.com/JerichoDing/cogo">GitHub</a>
        </nav>
      </header>
      <section aria-labelledby="workspace-title">
        <h2 id="workspace-title">Workspace preview</h2>
        <ShowcaseFrame />
      </section>
      <section aria-labelledby="home-gallery">
        <h2 id="home-gallery">Components</h2>
        <Gallery />
      </section>
      <section aria-labelledby="home-snippets">
        <h2 id="home-snippets">Code examples</h2>
        <Snippets />
      </section>
      <section aria-labelledby="home-features">
        <h2 id="home-features">Foundations</h2>
        <Features />
      </section>
      <footer><a href={`${import.meta.env.BASE_URL}skills.md`}>skills.md</a><a href={`${import.meta.env.BASE_URL}llms.txt`}>llms.txt</a></footer>
    </div>
  );
}
