export type BulletMark = 'bold' | 'italic' | 'underline'
export type BulletRun = { text: string; marks?: BulletMark[] }
export type Bullet = string | BulletRun[]

export type Experience = {
  company: string
  companyURL: string
  stack: string
  title: string
  dates: string
  bullets: Bullet[]
}

export type Project = {
  name: string
  url: string
  liveURL: string
  description: Bullet[]
}

export type Education = {
  school: string
  degree: string
  location: string
  dates: string
}

export type ResumeData = {
  layout: {
    marginTop: number
    marginBottom: number
    marginHorizontal: number
    sectionGap: number
    itemGap: number
  }
  sectionOrder: ResumeSection[]
  name: string
  email: string
  phone: string
  location: string
  website: string
  linkedin: string
  github: string
  summary: string
  experience: Experience[]
  projects: Project[]
  skills: string
  education: Education[]
}

export type ResumeSection = 'summary' | 'experience' | 'projects' | 'skills' | 'education'

export function bulletRuns(bullet: Bullet): BulletRun[] {
  return typeof bullet === 'string' ? [{ text: bullet }] : bullet
}

export function bulletText(bullet: Bullet): string {
  return typeof bullet === 'string' ? bullet : bullet.map((run) => run.text).join('')
}

export function projectBulletRuns(bullet: Bullet): BulletRun[] {
  if (typeof bullet !== 'string') return bullet

  // Preserve the styling that the original project template applied to plain text.
  const stackLabel = 'Stack: '
  const stack = bullet.indexOf(stackLabel)
  const stackStart = stack + stackLabel.length
  const parts = stack === -1 ? [bullet] : [bullet.slice(0, stackStart), bullet.slice(stackStart)]
  return parts.flatMap((part, index) => part.split(/(RubyLLM, OpenAI, and GoodJob)/).filter(Boolean).map((text) => {
    const marks: BulletMark[] = []
    if (text === 'RubyLLM, OpenAI, and GoodJob') marks.push('bold')
    if (index === 1) marks.push('italic')
    return { text, marks }
  }))
}

export function escapeLatex(text: string): string {
  return text.replace(/[&%$#_{}~^\\]/g, (char) => {
    const escaped: Record<string, string> = {
      '&': String.raw`\&`, '%': String.raw`\%`, '$': String.raw`\$`,
      '#': String.raw`\#`, '_': String.raw`\_`, '{': String.raw`\{`,
      '}': String.raw`\}`, '~': String.raw`\textasciitilde{}`,
      '^': String.raw`\textasciicircum{}`, '\\': String.raw`\textbackslash{}`,
    }
    return escaped[char]
  })
}

function line(value: string): string {
  return escapeLatex(value.trim()).replace(/[\r\n]+/g, ' ')
}

function bulletToLatex(runs: BulletRun[]): string {
  const text = bulletText(runs)
  const start = text.length - text.trimStart().length
  const end = text.trimEnd().length
  let offset = 0
  return runs.map((run) => {
    let latex = escapeLatex(run.text.slice(Math.max(0, start - offset), Math.max(0, end - offset)))
    offset += run.text.length
    if (!latex) return ''
    if (run.marks?.includes('underline')) latex = String.raw`\uline{${latex}}`
    if (run.marks?.includes('italic')) latex = String.raw`\textit{${latex}}`
    if (run.marks?.includes('bold')) latex = String.raw`\textbf{${latex}}`
    return latex
  }).join('')
}

export function resumeToLatex(data: ResumeData): string {
  const layout = { ...defaultLayout, ...data.layout }
  const hasUnderline = [
    ...data.experience.flatMap((item) => item.bullets),
    ...data.projects.flatMap((item) => item.description),
  ].some((bullet) => typeof bullet !== 'string' && bullet.some((run) => run.marks?.includes('underline')))
  const sections: string[] = [
    String.raw`\documentclass[letterpaper,11pt]{article}
\usepackage[letterpaper,top=${layout.marginTop}in,bottom=${layout.marginBottom}in,left=${layout.marginHorizontal}in,right=${layout.marginHorizontal}in]{geometry}
\usepackage{titlesec}
\usepackage{enumitem}
${hasUnderline ? String.raw`\usepackage[normalem]{ulem}` + '\n' : ''}\usepackage[hidelinks]{hyperref}
\usepackage{ifthen}
\usepackage{tabularx}
\usepackage{graphicx}
\usepackage[T1]{fontenc}
\usepackage{lmodern}
\usepackage{fontspec}
\newfontfamily\resumeicons{FontAwesome}
\usepackage{accsupp}
\usepackage{xcolor}
\definecolor{softblue}{RGB}{70,130,180}
\definecolor{mainHeading}{HTML}{f3622b}
\titleformat{\section}{\scshape\raggedright\large}{}{0em}{}[\color{black}\titlerule]
\titlespacing*{\section}{0pt}{${layout.sectionGap}pt}{${Math.max(layout.sectionGap, 6)}pt}
\setlength{\parindent}{0pt}
\setlength{\parskip}{0pt}
\setlength{\tabcolsep}{0pt}
\newcommand{\resumeItem}[1]{\item\small{{#1 \vspace{${layout.itemGap}pt}}}}
\newcommand{\resumeItemListStart}{\begin{itemize}}
\newcommand{\resumeItemListEnd}{\end{itemize}\vspace{-5pt}}
\newcommand{\resumeSubHeadingListStart}{\begin{itemize}[leftmargin=0.15in,label={}]}
\newcommand{\resumeSubHeadingListEnd}{\end{itemize}}
\newcommand{\resumeSubheadingConditional}[4]{\vspace{-2pt}\item\ifthenelse{\equal{#1}{} \AND \equal{#2}{}}{}{\begin{tabular*}{0.97\textwidth}[t]{p{0.68\textwidth}@{\extracolsep{\fill}}r}\ifthenelse{\equal{#1}{}}{}{\textbf{#1}} & \ifthenelse{\equal{#2}{}}{}{#2}\\\end{tabular*}}\ifthenelse{\equal{#3}{} \AND \equal{#4}{}}{}{\begin{tabular*}{0.97\textwidth}[t]{p{0.68\textwidth}@{\extracolsep{\fill}}r}\textit{\small #3} & {\small #4}\\\end{tabular*}}\vspace{-7pt}}
\newcommand{\resumeProjectHeading}[2]{\item\begin{tabular*}{0.97\textwidth}{l@{\extracolsep{\fill}}r}#1 & #2\\\end{tabular*}\vspace{-7pt}}
\newcommand{\resumeSubheading}[4]{\vspace{-2pt}\item\begin{tabular*}{0.97\textwidth}[t]{p{0.68\textwidth}@{\extracolsep{\fill}}r}\textbf{#1} & #2\\\textit{\small#3} & \textit{\small #4}\\\end{tabular*}\vspace{-7pt}}
\newcommand{\resumeCompanyHeading}[2]{\vspace{-2pt}\item\textbf{#1}\\[1pt]{\footnotesize #2}\vspace{3pt}}
\newcommand{\resumeIconText}[2]{\BeginAccSupp{method=escape,ActualText={#2}}#1\EndAccSupp{}}
\newcommand{\resumeHiddenText}[1]{\makebox[0pt][r]{\textcolor{white}{#1}}}
\newlength{\resumeLabelWidth}
\newlength{\resumeURLHeight}
\newlength{\resumeURLDepth}
% Keep extraction text out of view and out of the visible text flow.
\newcommand{\resumeHiddenURL}[2]{\begingroup\settowidth{\resumeLabelWidth}{\scriptsize #2}\settoheight{\resumeURLHeight}{\scriptsize #1}\settodepth{\resumeURLDepth}{\scriptsize #1}\addtolength{\resumeURLHeight}{\resumeURLDepth}\resizebox*{\resumeLabelWidth}{\resumeURLHeight}{\textcolor{white}{\scriptsize #1}}\hspace{-\resumeLabelWidth}\endgroup}
\renewcommand\labelitemii{{\small\textbullet}}
\pagenumbering{gobble}
\raggedbottom
\raggedright
\begin{document}`,
  ]

  const contactDetails = [
    data.email && String.raw`\resumeIconText{{\resumeicons\char"F0E0}}{}\resumeHiddenText{Email: }\makebox[0pt][r]{\resumeIconText{{\resumeicons\char"F0E0}}{}}\ \href{mailto:${line(data.email)}}{${line(data.email)}}`,
    data.phone && String.raw`\resumeIconText{{\resumeicons\char"F095}}{}\resumeHiddenText{Phone: }\makebox[0pt][r]{\resumeIconText{{\resumeicons\char"F095}}{}}\ ${line(data.phone)}`,
    data.location && String.raw`\resumeIconText{{\resumeicons\char"F041}}{}\resumeHiddenText{Location: }\makebox[0pt][r]{\resumeIconText{{\resumeicons\char"F041}}{}}\ ${line(data.location)}`,
  ].filter(Boolean).join(String.raw`\quad `)
  const leftHeader = [
    String.raw`\textbf{\Huge ${line(data.name) || 'Your Name'}} \\[6pt]`,
    String.raw`\small`,
    contactDetails,
  ].filter(Boolean).join('\n')
  const rightHeader = [
    data.website && String.raw`\resumeIconText{{\resumeicons\char"F109}}{}\resumeHiddenText{Website: }\makebox[0pt][r]{\resumeIconText{{\resumeicons\char"F109}}{}}\ \href{${safeURL(data.website)}}{${line(data.website)}}`,
    data.linkedin && String.raw`\resumeIconText{{\resumeicons\char"F08C}}{}\resumeHiddenText{LinkedIn: }\makebox[0pt][r]{\resumeIconText{{\resumeicons\char"F08C}}{}}\ \href{${safeURL(data.linkedin)}}{${line(data.linkedin)}}`,
    data.github && String.raw`\resumeIconText{{\resumeicons\char"F09B}}{}\resumeHiddenText{GitHub: }\makebox[0pt][r]{\resumeIconText{{\resumeicons\char"F09B}}{}}\ \href{${safeURL(data.github)}}{${line(data.github)}}`,
  ].filter(Boolean).join(String.raw`\\[4pt]`)
  sections.push(String.raw`\noindent\begin{tabular*}{\textwidth}{@{}l@{\extracolsep{\fill}}l@{}}
\begin{tabular}[t]{l}
${leftHeader}
\end{tabular} &
\begin{tabular}[t]{l}
\small
${rightHeader}
\end{tabular}
\end{tabular*}
\vspace{-4pt}\noindent`)
  const addSection = (title: string, content: string[]) => {
    if (!content.length) return
    sections.push(String.raw`\section{{\textcolor{mainHeading}{${title}}}}` + '\n' + content.join('\n'))
  }

  const renderedSections: Partial<Record<ResumeSection, { title: string; content: string[] }>> = {}

  if (data.summary.trim()) {
    renderedSections.summary = {
      title: 'Summary',
      content: [String.raw`\begin{itemize}[leftmargin=0.15in, label={}]`, String.raw`\item ${line(data.summary)}`, String.raw`\end{itemize}`],
    }
  }

  const experience = data.experience.filter((item) => item.company || item.title || item.dates || item.bullets.some((bullet) => bulletText(bullet).trim()))
  if (experience.length) {
    const items = [String.raw`\resumeSubHeadingListStart`]
    let previousCompany = ''
    for (const item of experience) {
      if (item.company && item.company !== previousCompany) {
        items.push(String.raw`\resumeCompanyHeading{${item.companyURL ? String.raw`\href{${safeURL(item.companyURL)}}{${line(item.company)}}` : line(item.company)}}{${item.stack ? `Stack: ${line(item.stack).replace(/\|/g, String.raw`$\mid$`)}` : ''}}`)
      }
      if (item.title || item.dates) {
        items.push(String.raw`\resumeSubheadingConditional{}{}{${line(item.title)}}{${line(item.dates)}}`)
      }
      const bullets = item.bullets.filter((bullet) => bulletText(bullet).trim())
      if (bullets.length) {
        items.push(String.raw`\resumeItemListStart`)
        items.push(...bullets.map((bullet) => String.raw`\resumeItem{${bulletToLatex(bulletRuns(bullet))}}`))
        items.push(String.raw`\resumeItemListEnd`)
      }
      previousCompany = item.company || previousCompany
    }
    items.push(String.raw`\resumeSubHeadingListEnd`)
    renderedSections.experience = { title: 'Experience', content: items }
  }

  const projectItems = data.projects
    .filter((item) => item.name || item.url || item.description.some((bullet) => bulletText(bullet).trim()))
    .flatMap((item) => {
      const title = [
        item.name && String.raw`\textbf{${line(item.name)}}`,
        item.url && String.raw`{\scriptsize ~\textbar~\textcolor{softblue}{\href{${safeURL(item.url)}}{\resumeHiddenURL{[${line(item.url)}]}{Source Code}\resumeIconText{Source Code}{}}}}`,
        item.liveURL && String.raw`{\scriptsize ~\textbar~\textcolor{softblue}{\href{${safeURL(item.liveURL)}}{\resumeHiddenURL{[${line(item.liveURL)}]}{Live Link}\resumeIconText{Live Link}{}}}}`,
      ].filter(Boolean).join('')
      return [
        String.raw`\resumeProjectHeading{${title}}{}`,
        String.raw`\resumeItemListStart`,
        ...item.description.filter((bullet) => bulletText(bullet).trim()).map((bullet) => String.raw`\resumeItem{${bulletToLatex(projectBulletRuns(bullet))}}`),
        String.raw`\resumeItemListEnd`,
      ]
    })
  if (projectItems.length) {
    renderedSections.projects = {
      title: 'Projects',
      content: [String.raw`\resumeSubHeadingListStart`, ...projectItems, String.raw`\resumeSubHeadingListEnd`],
    }
  }

  if (data.skills.trim()) {
    const skills = data.skills.split('\n').map((skillLine) => line(skillLine)).filter(Boolean)
    renderedSections.skills = {
      title: 'Technical Skills',
      content: [
        String.raw`\begin{itemize}[leftmargin=0.15in, label={}]`,
        String.raw`\small\item{${skills.map((skill) => skill.replace(/^([^:]+):/, String.raw`\textbf{$1}:`)).join(String.raw`\\`)}}`,
        String.raw`\end{itemize}`,
      ],
    }
  }

  const educationItems = data.education
    .filter((item) => item.school || item.degree || item.dates)
    .flatMap((item) => [
      String.raw`\resumeSubheading{${line(item.school)}}{${line(item.location)}}{${line(item.degree)}}{${String.raw`\normalfont ${line(item.dates)}`}}`,
    ])
  if (educationItems.length) {
    renderedSections.education = {
      title: 'Education',
      content: [String.raw`\resumeSubHeadingListStart`, ...educationItems, String.raw`\resumeSubHeadingListEnd`],
    }
  }

  const sectionOrder = normalizeSectionOrder(data.sectionOrder)
  for (const section of sectionOrder) {
    const rendered = renderedSections[section]
    if (rendered) addSection(rendered.title, rendered.content)
  }

  sections.push(String.raw`\end{document}`)
  return sections.join('\n\n')
}

function list(items: string[]): string[] {
  const entries = items.filter((item) => item.trim())
  if (!entries.length) return []
  return [
    String.raw`\begin{itemize}`,
    ...entries.map((entry) => String.raw`\resumeItem{${escapeLatex(entry.trim())}}`),
    String.raw`\end{itemize}`,
  ]
}

function safeURL(value: string): string {
  const url = value.trim()
  if (/^https?:\/\//i.test(url)) return line(url)
  return String.raw`https://${line(url)}`
}

export function blankExperience(): Experience {
  return { company: '', companyURL: '', stack: '', title: '', dates: '', bullets: [''] }
}

export function blankProject(): Project {
  return { name: '', url: '', liveURL: '', description: [''] }
}

export function blankEducation(): Education {
  return { school: '', degree: '', location: '', dates: '' }
}

export function blankResume(): ResumeData {
  return {
    layout: { ...defaultLayout },
    sectionOrder: [...defaultSectionOrder],
    name: '',
    email: '',
    phone: '',
    location: '',
    website: '',
    linkedin: '',
    github: '',
    summary: '',
    experience: [blankExperience()],
    projects: [],
    skills: '',
    education: [blankEducation()],
  }
}

export const defaultLayout = {
  marginTop: 0.5,
  marginBottom: 0.5,
  marginHorizontal: 0.5,
  sectionGap: 6,
  itemGap: -2,
}

export const defaultSectionOrder: ResumeSection[] = ['summary', 'experience', 'projects', 'skills', 'education']

export function normalizeSectionOrder(order: unknown): ResumeSection[] {
  const valid = new Set<ResumeSection>(defaultSectionOrder)
  const seen = new Set<ResumeSection>()
  const normalized: ResumeSection[] = []
  if (Array.isArray(order)) {
    for (const section of order) {
      if (typeof section === 'string' && valid.has(section as ResumeSection) && !seen.has(section as ResumeSection)) {
        seen.add(section as ResumeSection)
        normalized.push(section as ResumeSection)
      }
    }
  }
  for (const section of defaultSectionOrder) {
    if (!seen.has(section)) normalized.push(section)
  }
  return normalized
}
