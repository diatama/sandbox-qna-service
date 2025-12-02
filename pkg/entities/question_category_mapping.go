package entities

type QuestionCategoryMapping struct {
}

// CREATE TABLE question_category_mapping (
//     question_id UUID NOT NULL REFERENCES questions(question_id) ON DELETE CASCADE,
//     category_id UUID NOT NULL REFERENCES question_categories(category_id) ON DELETE CASCADE,
//     PRIMARY KEY (question_id, category_id)
// );
